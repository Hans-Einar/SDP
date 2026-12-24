# SDPTool Session workflow concern — T041

Owner Session0007 T041 selects the bounded design described in
[Session execution](../../../../04--Design/SDPTool/ProjectGovernance/Session-Execution.md).
This is a detail view of the existing SDPTool/SdpToolHost responsibility, not a
new software system or runtime container. Existing System.design and the separate
ModelGovernance concern remain authoritative at their scopes; no source migration
or replacement of their model histories is selected.

## Artifacts and status

- WORK--SessionLifecycle is the mutable TARGET, created through ModelGovernance
  with --initial because this new concern area has no accepted RELEASE.
- PROPOSAL--ObservedBaseline--24a4 is a frozen source-observed baseline of four
  bounded responsibilities at code 7850fdf. It is a comparison input, not an
  owner-accepted NOW release or a complete reconstruction of all existing PG.
- WORK history retains the initial empty baseline, observed-foundation checkpoint
  and target checkpoint. Do not edit metadata/checkpoints by hand.
- No CANDIDATE or RELEASE of the target exists. Model integration, exact-candidate
  review, code verification and accepted model release remain explicit obligations
  in PLAN-SDP-0018. This design turn does not close the PG assignment.

## Source ownership and language coverage

System.design selects design-core/0.6 and composes Foundation.design (bounded
existing responsibility projection), Workflow.design (planned Session ownership and
function allocation) and Contracts.design (shared command/effect/host boundaries and
four illustrative scenarios). ExternalOwnerCli and ExternalLeaderMcp are external
caller boundaries, not containers deployed by SDPTool. ExistingRunFoundation is
implemented at the four named responsibility scopes; SessionWorkflowDelivery is
planned. Stage predicates and crash invariants are specified in the linked contract.

SDL validates structure, ownership, message participation and declared scenario
ordering. Its modes are contexts, not an executable finite-state-machine grammar;
these sources do not simulate runtime guards or prove crash safety. No new language
profile or unsupported state/transition syntax is introduced.

## Reproduction and evidence

Build repository SDL and SDPTool commands. From repository root:

```sh
sdl check SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow/WORK--SessionLifecycle/System.design
sdl viewpoints SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow/WORK--SessionLifecycle/System.design --format static --output /tmp/sdp-t041-views
sdptool SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow model status work:SessionLifecycle --json
sdptool SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow model create blueprint from proposal:ObservedBaseline to work:SessionLifecycle --entry System.design --task SDP/04--Design/SDPTool/ProjectGovernance/evidence-T041/blueprint-task.json --output /tmp/sdp-t041-blueprint --json
```

[Evidence](../../../../04--Design/SDPTool/ProjectGovernance/Evidence-T041.md) pins the
actual source/tool hashes and output manifest. The diagnostic Blueprint intentionally
has no phase-specific change permissions, so ConstraintsPass is false. It is useful
overview/impact context, not an implementation-ready assignment. The baseline was
captured before canonical formatting; ModelGovernance and Blueprint parsing validate
its semantics. The current WORK passes the strict canonical SDL check.

Local .model-operations journals/backups remain on disk but are excluded from Git;
tracked WORK checkpoints and frozen provenance retain portable model history. No
pending model operation may be hidden by that exclusion. Generated views stay in
external output directories and must be rebuilt from validated source.

## T042 bounded implementation mapping

PGF1-C1 now implements the binding/persistence subset of SessionCoordinator and
RunRepository, with registration recovery through the existing publication
primitive. [Evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C1.md)
records the actual boundary. SessionWorkflowDelivery remains planned because
selection, canonical card effects, dispatch, design/model gates and disposition
are not all implemented. WORK :00002 remains the same authoritative TARGET;
no unsupported partial-status syntax or premature CANDIDATE/RELEASE is introduced.

A separate phase-scoped diagnostic Blueprint now passes its explicit constraints.
Its preliminary status and observed comparison baseline are retained; this is
same-context scope checking, not independent review or accepted NOW evidence.
The whole-workflow model review/integration/release obligation remains open.


## T043 checked selection mapping

PGF1-C2a implements a bounded SelectCoveredStep/PlanCardLifecycleEffects path through
SessionCoordinator and CanonicalEffectPublisher, with persistent intent/recovery in
RunRepository. Scoped claim checks and canonical history coordination participate
in that selection. The [evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2a.md)
retains code/test identity and limitations. No model source semantics changed;
WORK :00002 remains the supplied TARGET and validates unchanged. The aggregate
SessionWorkflowDelivery remains planned because design/dispatch/verification/model
release and complete disposition are not delivered. The scoped diagnostic Blueprint
was generated before implementation and its constraints pass; independent product
review and accepted model release remain unfulfilled gates.


## T044 design-admission mapping

PGF1-C2b1 implements the explicit assessment/routing subset of RequireDesignWork
and AdvanceWorkflowStage, reusing CanonicalEffectPublisher and RunRepository for
records/recovery. WORK :00002 validates unchanged; the pre-implementation diagnostic
Blueprint passes its scoped constraints. This is partial target implementation,
not an accepted NOW, independent review or model release. SessionWorkflowDelivery
stays planned until run integration, design/model handoff and verified disposition
are delivered. [Evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2b1.md)
records the bounded candidate and remaining obligations.


## T045 start/progress mapping

PGF1-C2b2 implements the no-design subset of AdvanceWorkflowStage and
DispatchAfterCommittedEffects through the existing run/controller foundation.
Canonical in-progress records precede ready-run creation; current assigned report
and candidate evidence precede verification-stage commitment. Required skill snapshots
and the full selected-card/contribution binding follow controller context. Unknown or
design-changing work retains RequireDesignWork/PGF3 gates.

WORK--SessionLifecycle :00002 remains unchanged TARGET. The scoped preliminary
Blueprint passes constraints; this does not accept the observed baseline or release
the model. Aggregate SessionWorkflowDelivery remains planned while disposition,
model handoff/release, integrated native validation and independent review are open.
[Evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2b2.md)
identifies the exact candidate, model validation and implementation limits.


## T046 verification/review mapping

PGF1-C2c1 implements the candidate-bound verification/review subset of
AdvanceWorkflowStage through existing evidence/review owners and ApplyCheckedRecordEffects.
All selected contributions remain in canonical journals and review context. No
CheckWholeCardDisposition or claim release is asserted. WORK :00002 stays unchanged
TARGET; the scoped diagnostic Blueprint passes constraints and source validation.
Aggregate SessionWorkflowDelivery remains planned until the remaining runtime,
independent review and model integration/release obligations are met.
[Evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c1.md)
retains exact code/model identities and the test boundary.


## T047 implementation mapping — PGF1-C2c2a

The existing CheckWholeCardDisposition target now has checked selected-step effects
for the no-design, owner-acceptance-not-required route: whole-card completion versus
contribution remaining scope, result publication and claim release before operational
completion. The scoped Blueprint constrains this subset; WORK :00002 sources remain
unchanged. SessionWorkflowDelivery remains planned: owner decisions, rework/dependency
progression, overall closure, leader/model handoff and acceptance/release are open.
[Evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c2a.md)
distinguishes synthetic report/review fixtures from native or independent PG review.


## T048 continuation and successor mapping

Owner decisions, retained rework/dependency history, eligible whole-plan completion
and explicit transfer of disposed contributions' remaining cards now implement bounded
parts of CheckWholeCardDisposition, PlanCardLifecycleEffects, ReconcileCoverage and
PersistSessionInstance. Adoption shares CanonicalEffectPublisher's writer reservation.
Session CLI/JSON/MCP entrypoints preserve the same service boundary. The terminal
adapter and native no-design closeout are separately evidenced.

[Transfer evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c3.md)
pins the final scoped diagnostic Blueprint and unchanged WORK :00002. No new source
semantics, accepted NOW, model release or independent model review is claimed.
SessionWorkflowDelivery remains planned until the integrated model/host/recovery and
acceptance obligations in PLAN-SDP-0018 are satisfied.

## T053 — Session-bound model inspection

WORK :00003 adds DesignGate.design and its System.design include. ModelGateAdapter
captures an exact assessed Session design basis before owner disposition. The SDL
scenario describes request/reply ownership; it does not grant approval or prove
runtime recovery. [Handoff contract](../../../../04--Design/SDPTool/ProjectGovernance/Session-Model-Handoff.md)
keeps impact assessment, actual design disposition, code verification and accepted
model release distinct. The phase task for PGF3-C1a passes Blueprint structural
constraints against proposal:ObservedBaseline; WORK remains preliminary and unreleased.

## T054 Session design handoff

ModelGovernance checkpoint 00004 adds RecordOwnerDesignDisposition,
RecheckApprovedHandoff and the OwnerDecidesOnInspectedDesign scenario.
The SessionCoordinator owns the decision. ModelGateAdapter supplies current
provider facts. The canonical publisher owns record effects. Checked SDL revision
`a472283ecba852c1e40fdef5c31d9af9730c5b0a2a20b9d7c21c9c72de8b051a` produced
36 diagrams and 101 static files. Use the
[T054 task](../../../../05--Implementation/SDPTool/ProjectGovernance/evidence-T054/design-task.json)
for this comparison against ObservedBaseline. Structural constraints pass.
[PGF3-C1b evidence](../../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1b.md)
covers the bounded implementation. The SessionWorkflow target remains preliminary
until its actual review, acceptance and authorized model release.

## C04 completion design · preliminary revision 00005

The owner requested a review draft. [Model evidence](../../../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Model-evidence.md)
pins the preserved 00004 proposal, the 00005 WORK and derived Blueprint.
Completion.design assigns responsibilities, CompletionContracts.design
defines reference exchanges and CompletionScenarios.design illustrates
the proposed interactions. Earlier reproduction examples describe their
respective historical checkpoints. The new checkpoint has no execution
approval, accepted candidate or release.

## C04-M3 review revision · 00006

[Revised evidence and generated interactions](../../../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Revision-evidence.md) compares the preserved ReviewedCompletion proposal from 00005 to the live WORK. ReviewBoundaries, ReviewContracts and ReviewScenarios extend the existing sources. The previous comparison remains historical. No accepted release or execution approval.
