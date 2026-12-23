# Baseline for C01 · 23 December 2026

[Decision](../Decision.md) · [Milestones](../03-Requirements/Plan.md#c01) · [Cases](../06-Verification/Acceptance.md)

**Read-only start under T060.** The owner has endorsed compiling distinct
context per agent role. The choice of index, adapter, budget and execution
mechanism is open. The first comparison below is a source inspection.
There has been no new pilot run, dispatch, model edit or acceptance.

## Reconciled inputs

- Product line `sdp/pg-session-design` at `38f6e29ca270f70f45510e402cb1bf46c82cab5a`.
  Compared to `f60da5464ce4381c5094cabdae1d98e34a5ceeb7`, 2128d0f and
  38f6e29 add T055–56 records. [Session 0007](../../../Sessions/session-%230007--Project_governance.md) adds T057 model
  preference, T058 documentation options and T059 symbol indexing. T060
  preserves them and records the planning instruction. See the
  [pinned hypotheses](https://github.com/Hans-Einar/SDP/blob/eafdfd38ba8182c7ba3c5fe31ad3121c653b7b9c/SDP/05--Implementation/SDPTool/ProjectGovernance/PG-Completion/Design-Study.md).
- The seven prior Activities are completed. 0008 remains the sole active
  record with Session 0007 and PLAN-SDP-0018. Its last event is
  `EVT-ACTIVITY-SDP-C6B6ED077E0E47FDBB1A34A0759509F0`.
  The adopted local store had zero execution Sessions, runs, assignments
  or queued Session host commands. The local lab store is separate.
  Unseen manual agents, remote stores and another machine were not verified.
- The pilot checkout was at 340d0dc after 5c01d35 and a287207. Eleven
  pre-existing untracked ledger locks only. The local read-only Session
  result matches the saved T055 view byte for byte at revision 2. Current
  coverage, admission, no selected step, no execution. Dispatch history
  shows superseded and completed entries. No pilot input or private receipt
  is copied here. Recheck these pins before any continuation.
- [Session 0008](../../../Sessions/session-%230008--Semantic_blueprints.md) is paused,
  [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) is at gate-review. Preserve the SDL-only path and request its
  independent disposition. [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) remains on hold including runtime
  capture, traces and simulation. Decide the narrow code-derived slice separately.

## Evidence by path

| Path | Demonstrated scope | Remaining gap |
| --- | --- | --- |
| No-design | [PGF4-C1](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF4-C1.md) and [PGF7-C1a](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF7-C1a.md) cover actual terminal question, reply, continuation, checks and bounded closeout. | Replay under the final build and preserve whole-card coverage. |
| Leader | [PGF2-C1c](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF2-C1c.md) covers an explicit host request and one native leader/Master chain. | Goal-fit intake, two independent Masters, conflicting third claim and reconnect under load. |
| Design fixture | [PGF3-C1a](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1a.md) and [PGF3-C1b](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1b.md) exercise reviewed inputs, real Go failure and repair, controlled release and retained card scope. Roles and decisions were simulated. | Real SAD, owner and Master path, interruption during promotion, final independent review. |
| New consultation | [PGF3-T055](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-T055.md) ran a read-only native Project Leader. The default host exceeded the scanner bound before send. The restricted launcher completed after superseding the unsent thread. Native SAD received a manual relay. T056 continued the same thread by relay. | Direct Session dispatch, bootstrap, durable attributed owner replies and supervision. T056 preferences are provisional. |
| Recovery and reuse | [PGF1-C2c3](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c3.md) covers disposed transfer and [PGF1-C2c4](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c4.md) reviewed quiescent rebind. | In-flight retirement, external dirty edits, active-host loss, retention and complete migration. |

**Owner-held.** The pilot still needs decisions about numbering, closed jobs
and restart guarantees. T057 recommends one high-effort SAD discussion when
authorized. No lab design approval, baseline permission, accepted model,
Master assignment or implementation. The T054 fixture release cannot discharge
this gate. Remote Steering remains a PGF9 obligation pending evidence or an
owner-named destination and resume condition.

## Models and reuse

The [SessionWorkflow inventory](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/README.md) describes
the frozen PROPOSAL--ObservedBaseline--24a4 at revision 00000 and the clean
SessionLifecycle WORK `29973936-d34d-4751-b15a-66c2d0f64a2b:00004`.
Source digest `a274d9dad652a83d8f6c7847eaa18a91ded136fd14b4bb80e0d85c4bbc8610ba`. The proposal compares selected
observations at 7850fdf. No accepted NOW is inferred. The observed PG model
tree has eight WORK heads and no CANDIDATE or RELEASE. All 28 local operation
journals observed there were done. Re-read model status before a design grant.

| Artifact | Head observed |
| --- | --- |
| [WORK--ActivityCommands](../../../SDL/ProjectGovernance/SDPTool/ActivityWorkflow/WORK--ActivityCommands/WORK--ActivityCommands.yaml) | `b3e45cab-c629-490b-9192-3ed2b4628387:00002` |
| [WORK--BeforeActivityCommands](../../../SDL/ProjectGovernance/SDPTool/ActivityWorkflow/WORK--BeforeActivityCommands/WORK--BeforeActivityCommands.yaml) | `73a3ef6f-6869-4b83-a6d8-993d2a8c4bda:00001` |
| [WORK--ObservedArchitecture](../../../SDL/ProjectGovernance/SDPTool/ArchitectureMigration/WORK--ObservedArchitecture/WORK--ObservedArchitecture.yaml) | `57cb1e54-2f1d-4c90-b445-df21a0d54dfc:00001` |
| [WORK--TargetArchitecture](../../../SDL/ProjectGovernance/SDPTool/ArchitectureMigration/WORK--TargetArchitecture/WORK--TargetArchitecture.yaml) | `933efa2c-ca83-470d-919b-8f574899bfc0:00001` |
| [WORK--InventoryNavigation](../../../SDL/ProjectGovernance/SDPTool/ReadingWorkflow/WORK--InventoryNavigation/WORK--InventoryNavigation.yaml) | `94d24550-d2ad-4d34-bf89-1677bbc85fd1:00002` |
| [WORK--ReadableNavigation](../../../SDL/ProjectGovernance/SDPTool/ReadingWorkflow/WORK--ReadableNavigation/WORK--ReadableNavigation.yaml) | `6fbb521b-120c-4c40-aebd-cf2713ddf462:00006` |
| [WORK--SharedRuntime](../../../SDL/ProjectGovernance/SDPTool/RuntimeDistribution/WORK--SharedRuntime/WORK--SharedRuntime.yaml) | `3ae7a55c-3c56-4ea7-a238-b880e563c853:00002` |
| [WORK--SessionLifecycle](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/WORK--SessionLifecycle/WORK--SessionLifecycle.yaml) | `29973936-d34d-4751-b15a-66c2d0f64a2b:00004` |

Any changed design needs WORK with real ancestry or an explicit initial
baseline. Reconcile competing edits, validate before generating NOW/TARGET
views, review change and preservation obligations and invalidate stale approvals.
Require exact verified candidate, predecessor and model release before applicable
closeout. Keep product, pilot and installer evidence separate.

| Reuse | Current boundary | Proposed check |
| --- | --- | --- |
| [SDL analysis](../../../../SDL/go/blueprint) and [retained bundles](../../../../SDPTool/blueprints/README.md) | Explicit design facts, exclusions, freshness and path/symbol/digest mapping. Symbols are opaque locators. | Resolve each approved endpoint against the exact build and report ambiguity. |
| [Model service](../../../../SDPTool/model) | WORK lineage, validation, merge and promotion. | Reobserve interrupted promotion before retry. |
| [Go Session service](../../../../SDPTool/governance/session.go), [application](../../../../SDPTool/governanceapp) and [MCP](../../../../SDPTool/governancemcp) | Stage, selection, holds, effects, claims and receipts. | One authorization and effect path across CLI, MCP and scheduled entry. |
| [Controller](../../../../SDPTool/governancecontroller) and [brief](../../../../SDPTool/governance/session_design_decision.go) | SessionDesignBrief carries task, WORK, Blueprint pins and unknown count. Two lists cap at 12 entries each and 256 bytes per item. More signals omissions. | Verify the actual first page, protect mandatory guards and provide bounded read-only expansion. |

## First comparison

At the product revision above, inspect the `LeaderHost.CoordinatorTools`
port. The sampled [leader](../../../../SDPTool/governancecontroller/leader.go) and
[review controller](../../../../SDPTool/governancecontroller/review.go) each call
it from Step. The host [Client method](../../../../SDPTool/governancehost/client.go)
and two test doubles in [leader tests](../../../../SDPTool/governancecontroller/leader_test.go)
and [review tests](../../../../SDPTool/governancecontroller/review_test.go) have the
named method. This is a useful read-only sample. It has no approved model
binding and establishes neither an exhaustive call graph nor interface conformance.

| Method | Result and cost observed | Limit or next measurement |
| --- | --- | --- |
| SDL-only brief | Field limits and overflow flag above. Existing delivery is a useful control. | No paired orientation task or complete declaration resolution. |
| Go 1.27.1, Linux amd64, CGO enabled | Offline `go list -mod=readonly -json ./governancecontroller ./governancehost` in SDPTool took 71 ms wall time once with the local cache. 7 + 11 selected non-test Go files total 93,942 bytes. socket_other.go excluded. | Package listing time only. Obtain typed edges for pinned workspace, variants, generated sources and overlays. |
| Two Go documentation queries plus source search | LeaderHost and Client.CoordinatorTools produced 602 bytes of documentation. Search found two production call sites. | Offline module lookup warnings and hidden embedded methods limit the result. Documentation size is no measure of prompt savings. |
| SCIP and TypeScript | No tracked .scip file. scip, scip-go, gopls and tsc absent from PATH. | No precision or refresh-cost measurement. Compare a matching index and native compiler next. A stale index cannot resolve a required binding. |

Prefer compiler-backed resolution for a selected Go profile with optional SCIP
navigation. A TypeScript portability fixture can reveal language-specific
assumptions before supporting a second production profile. Record limitations
for dynamic calls. Doxygen and comments can explain intent. They establish no
dependency or behavior by themselves. A nearby filename cannot establish identity.

Compare the same clean task, initial tree, host, model, permissions, budget
and oracle across the existing and proposed views. Track missed constraints,
verified result, exploratory reads, retries, elapsed time and tokens where
observable per role. These measurements are unavailable today. Treat 32
instructions and 64 KiB of first-page text as hypotheses only. Set thresholds
before testing. Split the assignment if a mandatory constraint would be omitted.

[Role views and failure examples](Examples.md) · [Earlier context study](../../../02--Requirements/BlueprintContext/Compiled-Context-Study.md) · [Adapter options](../../../04--Design/SDPTool/ProjectGovernance/Execution-and-Remote-Adapters.md)

This input snapshot predates the authorized study. See [measured findings](Findings.md) for the later isolated tool comparison and [model evidence](../04-Design/Model-evidence.md) for the new WORK.
