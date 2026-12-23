# Review request · ProjectGovernance completion

Review the proposal before any implementation. Return findings in Norwegian
for the owner. For each material finding give the requirement, design or
Session reference, a concrete failure scenario, its consequences, the smallest
correction and a test that would expose the error. Distinguish a blocker from
a useful refinement. Highlight missing owner decisions. Do not assume that
any proposed mechanism or numeric limit has been approved.

## What changed

The owner selected one Activity for completion. Activity 0008 is held.
Activity 0009 owns drafting and review. Session 0028 delivered a bounded
study. 0029–0031 prepared requirements, architecture and detailed design.
0032–0038 are planned only. Work on the existing implementation plan
remains paused. Neither the pilot nor the PG design has been accepted.

The proposal derives role-specific context, a typed step program and
independent checks from a common reviewed basis. The existing Session
service retains authority. The owner should be able to resume locally
without losing pending work or repeating a host effect. The new model
describes intended interactions. It is not a running implementation.

## Read in this order

1. Mandate and owner decisions.
2. Study and role examples.
3. Requirements and acceptance routing.
4. Architecture, design and validated viewpoints.
5. Implementation Session plans, roadmap and card map.

## Review questions

- Could a new request enter the wrong Session or bypass the mandatory
  Project Leader skill, board update, reviewed plan or owner decision?
- Can a new agent see both system orientation and enough detail about
  affected endpoints, protected neighbors, grants and missing coverage?
  Can a stale or partial index silently omit production code?
- Can a candidate pass functional tests while violating the approved model?
  Can a structurally correct candidate violate the behavioral contract?
- Can a crash, expired lease, lost acknowledgement, replan, conflicting
  Session or model promotion cause duplicate work or premature closure?
- Are the seven execution boundaries independently testable? Which should
  move, split or disappear to reduce time to the first useful delivery?
- Are the runtime guarantees adequately separated from what SDL can express?
  Which state, actor, interaction or decision is missing from the diagrams?
- Is the proposed remote Steering disposition sufficient while Hub remains
  separate? What evidence is mandatory for owner acceptance?

## Explicit decisions after review

The proposed production analysis scope begins with Go and keeps TypeScript
as a portability experiment. Confirm supported builds, mandatory relations,
required review and missing coverage policy. Decide a narrow code-context
scope independently of KB050 and KB059. Decide host and no-progress limits,
acceptable context overhead and required retention and recovery trials.
The pilot has separate owner questions. Resolve the held plan contribution
and cross-Activity claims before dispatch.

Review basis — WORK 29973936-d34d-4751-b15a-66c2d0f64a2b:00005 and
Blueprint 1ba183dc248a37bcc6fb044c931358b3ef593939f3d74e3c2697665595daf254.
Record changes against the exact reviewed basis. An external review supplies
advice. The owner decides scope, acceptance and permission to implement.

## Registration and verification

The management checks passed for 85 cards, 63 management records and
917 management events. The catalog shows 0008 held and 0009 active.
All eleven Activity Session creation snapshots and 33 linked milestone
references were verified. The seven implementation documents are planned
without execution bindings. C12 and C13 remain conditional. All 42 written
milestones and 51 original or proposed review rows retain their plan homes.

A clean WORK status, successful design-core/0.6 checks and a structurally
consistent Blueprint support review. The generated scenarios use ordered
messages with text references. In particular, the outcome of an uncertain
attempt depends on liveness and receipt values specified in the design.
The scenario name alone cannot prove that the guard fires. No native PG
run, pilot write, independent review, model release or product change was
performed in this work.

Snapshot 36773b9 · 2026-12-23. The following excerpts form a self-contained review copy. Repository links are shown as labels. The separate ZIP adds validated SDL, diagrams and Blueprint files.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/01-Mandate/Mandate.md`

# Complete ProjectGovernance from owner intent to verified delivery

## Need

The owner needs to discuss a design, understand its impact, decide what is authorized and leave a bounded job running on a Linux host. After a restart or change of agent, the project must still know what was agreed, what changed, what remains uncertain and who may decide next. A passing build alone can hide an architectural shortcut. A long conversation is a poor place to store the approved design, scope and evidence.

## Outcome

Deliver the complete selected ProjectGovernance (PG) workflow through the Go core in SDPTool. The owner can enter a goal, reuse applicable work, discuss options with the architect (SAD), approve an exact design, follow progress and intervene. A Project Leader can supervise bounded assignments, recover from interruption and return an independently checked result. A fresh agent can work from a small, reproducible view of the model and code. The same gates govern terminal, agent and unattended use.

One Activity owns the completion decision. Preserve the identity, open work and evidence of Activity 0008, Session 0007, PLAN-SDP-0018 and related plans. Reconcile ownership before activation. Every remaining obligation must have one authoritative delivery location, a named verification case and a recorded disposition. A Session may finish while its parent card stays open.

## Selected planning scope

1. **Close existing commitments.** Account for PGF1–PGF9, PG-A01–PG-A30 and any later authoritative additions. Cover both no-design and design routes, actual native roles, goal classification, work reuse, admission, claims, dialogue, replan, review, release, recovery, longevity, migration and final owner use.
2. **Connect approved design to current code.** Study existing indexers and compiler APIs. Specify explicit bindings, dependency and endpoint impact, preservation obligations, structural checks, behavioral checks and trustworthy evidence. Plan a real Go vertical slice and a TypeScript portability check. Decide the supported language and build matrix before implementation.
3. **Give each role a bounded view.** Compile the approved task, model delta, relevant source facts, protected surroundings and unresolved questions into a small first page. Inject it at launch. Allow scoped, revision-pinned detail lookup. Validate what the agent actually receives and measure whether it helps.
4. **Execute bounded work.** Evaluate a typed, versioned instruction projection of an existing Session step and a single-pass headless driver. Keep one durable authority for dependencies, decisions, claims, receipts and transitions. Agent proposals, trusted program checks and human approvals have different privileges.
5. **Prove the whole path.** Exercise pg_lab with real owner participation, real agents and a deliberate architectural defect that survives functional tests. Prove that PG detects the defect, supports repair and binds final evidence to the exact reviewed candidate. Repeat the selected combined matrix on a single final PG build.

## Decision rights and boundaries

- The owner selects scope and approves, requests changes or rejects a precise design. The owner decides reserved exceptions, cross-Activity changes, remaining risks and final acceptance. Planning selects these questions for study. It does not authorize implementation or overturn an earlier hold.
- The SAD proposes alternatives, explains endpoint changes and protects surrounding obligations. The Project Leader schedules admitted work. Masters and Workers act within grants. Reviewers independently assess the identified candidate. Governance services enforce checks and record decisions. No generated instruction may issue itself authority.
- ModelGovernance owns WORK history, ancestry, conflicts, CANDIDATE and RELEASE. Preserve legacy inputs. Distinguish the design being implemented, the PG product under test and the pilot application. A lab model release conveys no authority to publish SDP.
- The existing local controller and common Go service remain primary. Include the local inbox, attention, reply, status and steering contract. Validate the selected remote-Steering obligation or obtain an explicit owner decision on its destination. The separate PG Hub service, UI and deployment stay with KB-SDP-054. Leave issue #61, Ponsse, general runtime capture, simulation, a new universal parser and an arbitrary instruction VM outside this mandate.
- Use one accountable agent for normal preparation. Use actual concurrent roles only where the acceptance case calls for them and fresh independent review where required. Respect project quota, interruption and branch policy.

## Decisions and evidence

**Registration.** Record the actual need, current heads, overlap decision, card ownership, hold conditions and remaining acceptance matrix. Keep this Activity planned until it can be selected lawfully.

**Scope review.** After the study, show measured baseline, reuse options, costs and remaining uncertainty. Agree supported profiles, success criteria, disallowed shortcuts and what would invalidate a result. Record any scope change against the original need.

**Design review.** Present current and proposed viewpoints, bindings, proposed instruction examples, system boundaries, migration, negative tests and tradeoffs. Capture a decision on the exact validated WORK, Blueprint and scope before implementation. Any change to those selected inputs invalidates affected approval. The pilot design has a separate owner decision.

**Verification.** Attach candidate-specific inputs, outputs, uncertainty and independent review to the plan. Preserve failed attempts, demonstrate repair and replay interrupted effects without duplicate actions. Unknown mandatory evidence blocks advancement. Unresolved owner decisions remain visible.

**Completion.** Every selected original and added case has reproducible evidence on the accepted configuration, with explicit handling of any exclusions or changed requirements. All open work is completed or explicitly transferred by the owner with a destination, residual risk and resume condition. Report reduced scope as reduced scope. Record the actual owner trial and acceptance separately from technical verification. A PR, merge, public release and cleanup each follow their own authority.

## Operating discipline

Use the registered Activity and its six phase homes, typed plans and scoped Sessions. Keep architecture explicit inside the design contribution and link the canonical architecture and SDL sources. For each Session record its objective, accepted inputs, milestone keys, checks, artifacts, unresolved obligations and successor. At every handoff the next agent must be able to reconstruct the next permitted action from project records alone.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/02-Study/Findings.md`

# C01 findings · What a new agent can safely infer

**Use compiler results for required Go bindings. Use an index to find likely
sites quickly.** In the example both controller calls were visible in SCIP.
Following the interface's implementation relationships alone would have shown
the agent two test doubles and hidden the production adapter.

Input inventory · Role examples · Original checks

## M1 · Evidence paths

| Boundary | No design change | Design change |
| --- | --- | --- |
| Intake | T048 used a bound lab assignment and explicit no-design assessment. | T054 used a synthetic baseline, two WORK branches, merged facts and a retained Blueprint. |
| Discussion | Native Master stopped for a question. A fixture reply arrived through the terminal and a fresh attempt continued. | Fixture roles supplied approval. In the later separate trial, a native leader and SAD communicated through manual relay. |
| Candidate | The real edit passed a byte check and a fresh native reviewer examined the lab result. | An actual failing Go test blocked verification. Rework and renewed fixture approval preceded the repair. The reviewer was simulated. |
| Disposition | Whole-card completion, Session and plan disposition and removal of the claim were observed. | Controlled release and partial-card retention were demonstrated. Live owner approval, interrupted promotion and the combined native journey remain open. |

Replayed the existing pilot view read-only. It matches revision 2 at admission.
No step is selected. A direct SAD dispatch, persisted owner decision and Master
handoff remain missing. Identity reuse, closed-job handling and restart guarantees
were returned for discussion. Keep these decisions separate from the PG design.
A late retry after a correction should replay the original receipt without
mutating current state in the proposed example. This is a test proposal only.

## M2 · One port inspected three ways

The isolated source archive is SDP commit 2c15645b18e175728d6074c090afd282661ba85f,
directories SDPTool, SDL/go and SDUI/go. Linux amd64, CGO enabled, Go 1.27.1,
four logical Go processors, read-only module mode, offline during measurement.
Tool installation and compilation occurred in a temporary workstation cache.
All timings are single observations with changing cache state. They cannot
establish relative latency, savings or production budgets.

The independently inspected declaration is
LeaderHost.CoordinatorTools.
Production calls appear in leader
and review.
Open returns the actual
Client supplied to both
leader and
review constructors.
The two additional method implementations are test doubles. The concrete
client also has a test call. Keep these categories separate.

| Input | Direct production calls | Production method linked to interface | Test implementations | Observed cost |
| --- | --- | --- | --- | --- |
| Existing SDL/brief | No binding available | Unknown | Unknown | No matching modeled identifier in inspected PG design sources. No real task prompt measured. |
| gopls v0.25.0 | Both, plus one concrete test reference | Client | Both | References 355 ms, implementation query 2,760 ms, separate CLI processes |
| scip-go v0.2.10, two packages | Both | Client declaration exists. No matching implementation edge in the serialized data | Both | 47 documents, 1,351,466 bytes, 2,916 ms to index |
| Same index extended to command wiring | Both | Same missing edge | Both | 67 documents, 1,802,092 bytes, 446 ms with warmed caches |

The first index took roughly 3.5 ms to read and decode plus 7 ms to scan
in an existing Python process using the SCIP v0.10.0 schema. These are local
lookup costs only. The second scope checked whether including the host wiring
restored the edge. The result held across both inputs. The cause inside the
indexer is unresolved. A build of the existing controller passed in 1,720 ms.
Coverage is local to this one endpoint, build and tool set.

### Reproduction

From the archived SDPTool directory with the Go toolchain and modules available,
use GOFLAGS=-mod=readonly, GOWORK=off, GOPROXY=off and GOMAXPROCS=4.

```sh
gopls implementation governancecontroller/leader.go:21:4
gopls references github.com/Hans-Einar/SDP/SDPTool/governancecontroller.LeaderHost.CoordinatorTools
go build -o /dev/null ./cmd/sdp-controller
scip-go index --repository-remote=github.com/Hans-Einar/SDP --module-version=2c15645b18e1 --go-version=go1.27.1 --output=index.scip ./governancecontroller ./governancehost
```

Repeat indexing to a different output with ./cmd/sdp-controller included.
Decode Index.documents. Match the interface member symbol ending in
`/LeaderHost#CoordinatorTools.`. Count non-definition occurrences separately
from SymbolInformation.relationships with is_implementation targeting that
exact symbol. Inspect concrete declarations and reverse references as well.
Initial location-only and unqualified reference requests failed in this gopls
CLI. Only the successful fully qualified query was counted.

## M3 · Route proposed for review

1. Preserve the existing SDL-only brief and no-design route. Start at one
   reviewed port with two consumers and a negative control that crosses
   the boundary while tests still pass. Validate the binding directly in Go.
2. Let SCIP accelerate neighborhood discovery. Recheck stale or missing edges
   against the selected compiler profile. Missing mandatory facts block the
   affected check. Dynamic calls and unsupported variants stay explicit.
3. Compare separate role views on the same authorized change. Capture the
   delivered first page, omissions, correct decisions, searches, tokens,
   retries and time. No agents were launched for this study. Actual prompts,
   token counts, exploratory reads and user benefit remain unmeasured.
4. Start with one production Go profile and a TypeScript feasibility fixture.
   Review KB050 independently. Seek only narrow code-context approval under
   KB059. Leave runtime traces, simulation, Hub and pilot edits out.

An SDL-only strategy has the lowest operating cost but leaves source bindings
unknown. An index-only strategy risks the observed omission. A compiler-only
strategy is the simplest credible first implementation. Add the optional
index only if repeated lookups justify refresh and storage cost.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/02-Study/Examples.md`

# C01 examples for discussion

Baseline · Cases · Design plan

These examples describe proposals. They make no pilot decision. Keep the
existing Go service authoritative for each effect. Derive three distinct
outputs from the reviewed change and selected Session step.

1. A bounded program orders eligible actions and names trusted handlers.
2. A context package prepares one role for one action.
3. Independent checks test approved change and preservation obligations.

## One change, five agent views

Suppose a disposable example service must return the original receipt on a
retry of the same key and payload. A storage port performs one atomic operation.
Only the adapter may call the database driver. The consumer contract must
survive. The policy for a conflicting payload is deliberately unresolved.

| Recipient | First page | Expansion and guard |
| --- | --- | --- |
| Project Leader | Goal, covered step, claims, remaining budget, holds and decision owner | Inspect permitted status and receipts. Route unresolved policy to the owner. |
| SAD | Baseline, proposed port, impacted consumers, alternatives and uncertainty | Inspect selected model and bindings. Propose a WORK delta only under a design grant. |
| Master | Accepted delta, dependency order, test obligations, write set and integration risk | Inspect permitted neighboring contracts and coordinate only assigned work. No grant expansion. |
| Worker | One operation, exact adapter declaration, permitted files, caller constraint and one required check | Read the relevant port and test. Escalate if the caller must change. No implicit access to the Master's other work. |
| Independent reviewer | Exact candidate, approved contract, protected sites, both negative controls and missing evidence | Inspect fresh facts and diff without implementation writes. Record an independent verdict. |
| Owner | Before and after, consequences, uncertainty, exact revision and requested decision | Authenticated approval, change request or rejection. No delegated acceptance. |

Bind role, action, grant, task, policy, source snapshot, model and Blueprint
pins into the stable manifest. Separate launch time from reproducible content.
Put mandatory protections before optional detail. Use capped read-only MCP
queries with typed handles for omitted neighbors. Log missing and refused
facts. Treat embedded comments and issue text as data. Enforce allowed paths
outside prompts and check the resulting tree including adds, deletes and renames.
A fresh orientation task must demonstrate actual receipt. A link or a generated
package alone is insufficient.

## Binding and fault oracles

Record the reviewed SDL identity, side, revision, direction, contract, role,
allowed and forbidden relationships, cardinality, accepted mapping and who
accepted it. Pin tree, overlays, generated files, build options, dependencies,
adapter and index versions, language, declaration, receiver, signature and
location. Require both implementations when the approved port has two.
A target may legitimately be absent in the baseline. Unresolved callers,
ambiguous mappings or unsupported dynamic edges stay visible.

| Synthetic candidate | Behavior after lost reply | Structural check | Result |
| --- | --- | --- | --- |
| Service bypasses the port | Returns the original receipt | Names the forbidden driver edge | Block even if all functional tests pass |
| Port restored, fresh receipt on retry | Different receipt or two writes | Allowed edge | Block on behavior |
| Both repaired | Same receipt, one write including concurrent retry | Only approved edges | Eligible for review on this candidate |
| A protected input changes after review | Earlier result retained | Pins differ | Stop and renew affected decisions and checks |

## One step on paper

For a selected design change, inspect scope, approved WORK, claims, binding
and limits before issuing any effect. Link each action to its predecessor
receipt, current grant and expected output. Bind versions and refuse cycles,
unknown operations, forged grants and arbitrary commands before execution.

| Action in order | Authority | Result required before continuing |
| --- | --- | --- |
| Inspect and assess | Existing service and Project Leader | Current coverage, resolved design impact and Blueprint applicability |
| Propose and validate | SAD and model provider | Validated delta and affected consumers |
| Decide | Owner only | Decision for these exact inputs |
| Implement and test | Scoped Master or Worker, then trusted profiles | New candidate plus both check reports |
| Review and verify | Independent reviewer and PG | Verdict on identical candidate and required evidence |
| Dispose | Owner and ModelGovernance where required | Verified model promotion, predecessor, receipt and retained shared scope |

A no-design assessment follows its own evidence requirements. Do not create
a dummy model. Any repair needs a new attempt, refreshed facts and context
and a fresh eligibility check.

## Proposed single-pass controller

These are readouts over existing Session projections.
Each invocation reconciles outstanding effects before requesting at most one
action. The output column proposes operator messages. It adds no durable stages.

| Observation | Permitted action | Output or restart condition |
| --- | --- | --- |
| No selected step at admission | Show eligibility | Idle until selection |
| Design or waiting-owner | Surface the precise missing decision | Wait for authenticated input |
| Eligible implementation, verification or review | Recheck dependencies, claims and lease. Persist one request | Report its receipt |
| Live host with current attempt | Observe progress only | Wait for completion, authorized stop or a bound |
| Missing acknowledgement or expired lease | Reconcile the original operation | Block retries until the effect is known |
| Rework or repeated failure | Retain evidence and check budget | Retry only with valid scope and budget. Stop on no progress |
| Disposition or completed work | Check required evidence, model release and remaining card scope | Report the actual blocker or confirmed terminal receipt |

Candidate or evidence changes and valid read-only results can signal progress.
Measure elapsed time, attempts, identical failures and resources. Recommend
stopping on uncertainty, owner decisions or exhausted limits. Select numeric
limits at C02. Keep the existing app-server controller first. Require any
additional launcher and remote adapter to pass the same local principal,
revision, replay and grant checks. Demonstrate the selected remote capability
or record an explicit transfer before PGF9. No scheduler was installed.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/03-Requirements/Requirements.md`

# C02 · Requirements for owner review

**Desired result.** From a terminal or supported agent surface, the owner can
inspect a proposed change, control its scope, leave it unattended and return
after an interruption to the same assignment, evidence and pending decisions.
An independent reviewer can explain what the delivered code preserves and
what remains unknown.

Mandate · Routine selection · C01 findings · Case routing

## Existing contract

Retain every PG-A01–30 predicate
and original PGF disposition. A row groups checks for reading. Each case keeps
its own acceptance result and lead milestone in the register.

| Responsible actor | Required outcome | Refusal or recovery | Cases |
| --- | --- | --- | --- |
| Project Leader | Load the mandatory compatible skill at each coordination turn. Classify read-only question, covered request, scope revision, ambiguity or new need. | No writer on a question. Explain ambiguity. A distinct unrepresented change requires a new primary card, Session and card-derived plan before assignment. Reuse adequate records. | A01–03, A19, A24 |
| PG service | Validate owner authority, card, selected plan milestone, Session step, policy, grant and claims at launch, steering and resume. | Missing, foreign, stale or conflicting access blocks only affected work. Retain in-flight obligations across migration. | A04–05, A10, A20, A22, A28–29 |
| SAD and owner | Record impact and Blueprint decision separately. Require governed SDL WORK for any design change. Present actual baseline, TARGET and preserved obligations. | Unknown impact, a missing required Blueprint or stale approval blocks work. Preserve justified no-design Maintenance without a model store. | A17, A21–23 |
| Controller | Handle durable question, stop, reconnect, repair and takeover through terminal and MCP. Record agent activity, tool use and gaps separately. | Preserve the original attempt after lost acknowledgement. Never infer completion from silence, agent exit or elapsed time. | A11–15, A18, A26–27, A30 |
| Verifier, reviewer and owner | Check the exact candidate, preserve failures, rerun affected evidence, obtain required independent review, confirm model disposition and update the board. | Block stale results and partial closure. Recover interrupted effects without repeating work. Keep shared cards open for outstanding scope. | A06–09, A16, A23, A25, A27 |

Existing cases are mandatory within their stated scope. The original record
governs any discrepancy. PGF9 retains remote Steering until demonstrated or
explicitly transferred with risks and resume conditions.

## Proposed additions and decisions

These identifiers are stable draft references. X numbers retain their original
negative cases and milestone owners.
An owner decision is required to adopt, amend or exclude each addition.
A selected mandatory check requires positive evidence. A missing result blocks
the affected operation. Advisory measurements cannot suppress failures.

| Requirement | Role and positive result | Negative control | Evidence provider |
| --- | --- | --- | --- |
| SDPTOOL-REQ-PG-01 · X01 | SAD shows validated, revision-bound views, baseline type, model ancestry and merge result. | New design with no RELEASE, unresolved conflict or changed approved input. | ModelGovernance inventory and exact owner record |
| SDPTOOL-REQ-PG-02 · X02 | A worker can reproduce normalized facts for an identical build context. | Dirty overlay, generated input, tool, dependency or build flag changes invalidate the affected cache entry. | Language adapter and source manifest |
| SDPTOOL-REQ-PG-03 · X03 | Map a reviewed endpoint to required production declaration, implementations and consumers per variant. | Test-only resolution, ambiguous rename or unsupported dispatch cannot satisfy required coverage. | Go type analysis and portability report |
| SDPTOOL-REQ-PG-04 · X04 | Keep an approved service boundary on the candidate. | Direct driver bypass fails with the exact edge even if functional tests pass. | Independent structural checker |
| SDPTOOL-REQ-PG-05 · X05 | Preserve retry behavior under an identical request. | A well-typed repair returning a new receipt fails. | Trusted behavioral test on the same digest |
| SDPTOOL-REQ-PG-06 · X06 | Deliver one task-specific first page to each assigned role before editing. | A role swap, required overflow, untrusted instruction or missing protected consumer stops unauthorized work. | Controller receipt plus fresh-agent orientation check |
| SDPTOOL-REQ-PG-07 · X07 | Resolve scoped read-only details and compare outcome and cost by role. | Reject stale, out-of-grant and path-escaping requests. Report misses even if faster. | Lookup audit and matched-task evidence |
| SDPTOOL-REQ-PG-08 · X08 | Derive an immutable typed program deterministically for one selected step. | Refuse unknown handlers, forged permissions, cycles and unregistered profiles before effects. | Service validator and digest comparison |
| SDPTOOL-REQ-PG-09 · X09 | Execute at most one eligible action per pass. | Race, duplicate, lease expiry and no progress cannot cause duplicate work. | Operation receipts, liveness observations and operator readout |
| SDPTOOL-REQ-PG-10 · X10 | Refresh unaffected work while invalidating affected evidence after drift. | Substitute a protected file, model head or reviewer input immediately before publication. | Full-tree manifest and PG decision record |
| SDPTOOL-REQ-PG-11 · X11 | Recover pending publication, promotion and evidence under capacity pressure. | Restart near a storage limit. No lost receipt, silent truncation or duplicate promotion. | Fault run and before/after stores |
| SDPTOOL-REQ-PG-12 · X12 | Owner inspects, replies, takes over and returns control without changing assignment identity. | Remote or replayed input cannot bypass local authorization. | Native trial, authenticated principal and owner verdict |

## Support and trial proposal

- First supported target for the new analysis is one pinned Linux amd64 Go
  workspace with explicit CGO, generated files and overlay manifest. Separate
  test and production variants. TypeScript is a portability experiment.
  Preserve the existing Codex 0.164.0 floor and capability-test later hosts.
  At integration exercise the floor and a later available compatible host.
- Require all mandatory protections to be visible, zero unauthorized writes,
  zero duplicate effects and correct positive and negative controls. Require
  complete coverage of the enumerated fixture edges. Unbounded dynamic
  dispatch carries no completeness claim.
- Propose three matched repetitions per selected role and task for the
  context comparison. Report raw outcomes, median startup, time to first
  correct action, reads, tokens if observable and retries. Hold the optional
  optimization if it misses a constraint or worsens verified outcomes.
  Measure overhead before setting a production latency target. No fixed
  time or token improvement is promised.
- Use the agreed bounds of each live transport. Trial limits of 32 operations
  and 64 KiB per initial page are upper hypotheses, capped by the smaller host
  limit. Split required overflow. Test limits at one below, at and one above.
  No timer, remote deployment, runtime recording or arbitrary command execution.

## Decisions awaiting review

Confirm the narrow code-derived scope separately from KB050 and KB059,
the required build profiles, mandatory evidence, comparison and endurance
limits, residual remote Steering and which actions may run unattended.
Keep design approval, grant expansion, exceptions and final acceptance
reserved to the authenticated owner. Continue into architecture on these
assumptions for review only.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Architecture.md`

# C03 · ProjectGovernance architecture for review

**Recommendation.** Keep the Session service as the only authority for
advancing a step. Build three read-only products from its selected inputs.
A program describes possible actions, a role view describes one permitted
action and an independent oracle describes the evidence required to accept it.
Recheck authority when a caller actually requests an effect.

Scope and requirements · System boundary · Earlier design · Remote coordination

## M1 · Current and proposed boundaries

The current application operations
and MCP adapter expose Session
operations. The core projects
coverage and stage. Session work
ties execution to claims. The host controller
handles requests. A bounded design brief
can already travel with an assignment. Direct Session SAD dialogue and
compiler-confirmed endpoint coverage still need implementation.

The following TARGET diagram includes proposed logical units in the same
SDPTool system. Arrows express requests or data dependencies. Only the
trusted controller starts a host process.

```mermaid
flowchart LR
    CLI[Owner CLI] --> B[Local command boundary]
    MCP[Leader MCP] --> B
    T[Single scheduled invocation] --> B
    B --> S[SessionCoordinator]
    S --> R[RunRepository]
    S --> K[KanBanTransitionPlanner]
    K --> P[CanonicalEffectPublisher]
    S --> M[ModelGateAdapter]
    S --> D[StepProgramCompiler]
    S --> F[SourceFactResolver]
    S --> C[RoleContextCompiler]
    S --> V[ConformanceEvaluator]
    S --> H[HostActionGateway]
    H --> X[Trusted controller]
    X --> A[Isolated agent or registered test runner]
    F --> G[Go type analysis and optional index]
    M --> W[ModelGovernance and Blueprint catalogue]
    P --> L[Canonical project records]
    R --> O[ObservationProjector]
    O --> B
```

| State or derived product | Sole writer and boundary | Readers and failure response |
| --- | --- | --- |
| Owner decision and next permitted transition | SessionCoordinator through the existing service after principal, expected revision and claim checks | All entrypoints read the same view. Refuse a stale decision and show the new basis. |
| Session instance, operations, attempt mapping, pending effects | RunRepository through the existing durable store | Controller reconciles by durable identity. Unknown host state blocks another attempt. |
| Card state, plan and history | CanonicalEffectPublisher applies the checked intent prepared by KanBanTransitionPlanner | Compare preimages and postconditions. Preserve unrelated edits and shared scope. |
| WORK, conflicts, approved input and RELEASE evidence | ModelGovernance owns artifacts. ModelGateAdapter checks current pins against the owner decision. | SAD proposes edits. PG refuses stale approvals and unresolved model disposition. |
| Source facts | SourceFactResolver asks isolated language adapters for the selected build | Content-addressed, disposable cache. Report unsupported edges and refresh on drift. |
| Step program | StepProgramCompiler derives a schedule for one selected step | Service validates the next action. No separate execution cursor. |
| Agent first page and detail handles | RoleContextCompiler projects the current grant and known facts | Host gateway records delivery. Read-only queries recheck authorization. Expired handles reveal no paths. |
| Obligations and verdicts | ConformanceEvaluator derives checks independently of the implementation response | Trusted execution supplies observations. Fresh review and owner acceptance remain separate. |
| CLI, MCP and future remote readouts | ObservationProjector derives status, wait reasons, receipts and uncertainty | An adapter cannot persist a replacement decision. Local access remains available if a remote client fails. |

## M2 · Tradeoffs and trust

- **Compiler first, optional index.** Native Go type analysis resolves builds
  and implementation relationships. SCIP can accelerate repeated navigation
  when its manifest matches. The measured omission
  makes index-only acceptance unsafe. A universal parser would duplicate
  language tooling. A TypeScript fixture should test the adapter contract.
- **Keep projections in the Go core.** A separate daemon would need its own
  availability, storage, principal and retry protocol. Split only the bounded
  analysis process when resource isolation requires it. Use an explicit file
  manifest, read-only checkout, no credentials, no network by default, a time
  and memory limit and a validated response. Do not execute repository hooks
  or commands from source comments.
- **Reuse the local controller.** A one-pass caller is easier to interrupt and
  recover than a persistent queue manager with independent scheduling state.
  Keep the Codex 0.164.0 compatibility floor. Negotiate required capabilities,
  isolated role tools and actual delivery. Missing required capability produces
  an explicit unsupported outcome. Never silently broaden the tool set.
- **Keep review independent.** Never transfer hidden reasoning or unrelated
  conversation. Only the approved contract, observable decisions, necessary
  source context, candidate and check evidence cross the review boundary.
  Treat all retrieved source, host output and agent reports as untrusted data.

## M3 · One transition, three callers

Suppose the current step has one unresolved owner decision. CLI status and
MCP inspection return the same decision ID, basis and allowed actions. A
scheduled invocation reconciles live effects and returns waiting. An agent
may recommend a response. Only an authenticated owner can record the choice.
A later CLI or authorized leader request competes for the same operation on
the current revision. The service commits one assignment intent and its
effects, then releases it for controller observation. A competing scheduled
request sees the existing intent or a stale revision and re-reads. A lost
reply is resolved from the same operation. A host crash leaves uncertainty
until observed. No new agent may be started on lease expiry alone.

Retain the original routine version and frozen inputs for ongoing work.
Introduce optional typed records through a negotiated profile. Existing
sessions continue under their pinned semantics. Only quiescent reviewed
adoption or an explicitly reconciled successor can select new behavior.
Reject unsupported mandatory fields. Preserve failed and accepted attempts
and small durable receipts while any reference is live. Allow eviction of
derived indexes and unreferenced previews only. Exercise restoration before
compaction. At capacity stop with a visible reason.

**Decision pending.** Review local authority, the four proposed units,
read isolation, the first build matrix and retention limits. Remote Steering
must still be exercised or explicitly transferred before PGF9. The separate
Hub UI, service, deployment and general runtime capture stay outside scope.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Design.md`

# C04 · One governed change from request to disposition

**Review draft.** Requirements define
the expected results. Architecture identifies the writers.
Model evidence pins the actual validated WORK. The
contracts and numeric defaults below are proposals. No new operation is
available by virtue of this document.

## 1. Resolve one decision basis

Start with the authenticated project and selected Activity. Resolve the
existing card contribution, plan ID and milestone, Session instance and
step, routine version, owner decisions, scope and claims. Keep structured
principal identity separate from prompt attribution. Record both the
ordered source revisions and the semantic selection. The owner can inspect
the actual change and consequences before deciding.

| Input | Validation at admission and every continuation | On change |
| --- | --- | --- |
| Card, plan, Session | Resolve exact IDs, current state and selected coverage. Compare canonical preimages. | Refresh unrelated valid appends. Quiesce affected work and reconcile removed steps explicitly. |
| Design | Record impact and Blueprint applicability independently. Reference exact WORK and validated views. | New behavior or contract requires WORK. Recompute affected scope, interaction and evidence. |
| Baseline | Identify accepted RELEASE or explicitly declared first baseline. Keep product, model and pilot identities separate. | A historical proposal supports comparison only. Refuse invented ancestry. |
| Permission | Resolve principal, role, selected operation, read set, allowed writes, protected subjects, cost limits and expiry. | Refuse stale grants. Narrow the task or request a new decision. |
| Candidate | Snapshot tracked changes, untracked additions, deleted and renamed paths, dependency versions and generated inputs. | Invalidate affected checks, comparison and review. Preserve historical attempts. |

A binding plan must represent at least one complete card contribution. If
the owner asks for something new while agents are working, classify it before
changing their scope. A pure question only reads state. Covered work reuses
its existing route. A coherent amendment follows impact assessment and
reviewed replan. For a distinct uncovered goal, explain the gap, register
the primary card and establish a Session and plan before dispatch. Never
attach an unrelated task merely because it shares a repository.

## 2. State and authority

This table refines the existing Session design.
Conditions are checked by the Go service. The SDL scenarios illustrate
ordered interactions. Waits, host state, pending effects and CardState are
independent projections.

| Observation | Required guard and action | Stop or recovery |
| --- | --- | --- |
| Admission | Resolve selection, dependencies, ownership and compatible routine. Assess impact. | Block on missing skill, unknown impact, overlap or stale binding. |
| Design | SAD receives the question and authorized references. Return alternatives and validated WORK. The owner chooses approve, request changes or reject against the exact basis. | No vote by inference. A change request supersedes the old basis. A rejection closes that proposal and preserves remaining scope. |
| Implementation | Require current design decision or justified no-design route. Check real write grants, claims and protected context. Prepare one attempt after record effects commit. | Unknown acknowledgement requires reconciliation. Denied access returns a visible reason. |
| Verification | Bind observations to the exact candidate. Run mandatory structural, behavioral and negative checks under registered profiles. | Failed, unknown or contradictory mandatory evidence blocks. Keep failing artifacts. |
| Review | A fresh reviewer examines approved obligations, full change and independent reports. Verify identity and independence. | A material finding or changed candidate returns to rework. |
| Rework | Retire or reconcile the previous live attempt, bind a new one and refresh the affected work. | Changed design re-enters design review. Repair cannot enlarge authority. |
| Waiting for owner | Show one decision ID, options, consequences, applicable revision and a way to reply from the terminal. | Repeated reminders do not create new decisions. Ignore expired or wrong-principal replies with an explicit refusal. |
| Disposition | Confirm required acceptance, model verification and remaining card scope. Publish checked effects. | Interrupted publication reconciles matching postconditions. Conflicting preimages stop for intervention. |

A selected backlog card enters ready while waiting for an authorized worker,
then in-progress during work. A recorded pause can return it to ready.
Use gate-review only for a concrete owner review. Update worklog, index,
references and ledger with the same checked intent. Keep a shared card open
when one Session finishes. Never infer card completion from host completion.

## 3. Source and model contracts

The following fields describe typed values at the provider boundary. The
current SDL profile carries text references to these values. Validate and
resolve them outside the model before trusting them.

| Value | Required content | Acceptable result |
| --- | --- | --- |
| Endpoint binding | SDL identity, side, head, role, direction, contract, build variant, required cardinality and approval source | Explicit add, preserve, remove, prohibit or unresolved. A rename requires reviewed continuity. |
| Source manifest | Repository tree, overlay inventory, dependencies, generated sources, OS, architecture, CGO, tags, compiler and adapter versions | Ordered normalized facts identified by digest. Never substitute a nearby checkout. |
| Site | Module, package, receiver, declaration kind, signature, location, variant and production or test role | Resolved, absent, ambiguous, stale or unsupported with reason. Surface uncovered callers. |
| Edge | Source and destination identities, relation, provider, scope and evidence | Distinguish direct, inferred and unknown. No claim of complete dynamic reachability. |
| Obligation | Rule ID, affected subject, baseline and target expectation, severity, check profile and evidence source | Pass, fail, unknown or conflicting. Required checks must pass individually. |
| Report | Basis, candidate, check identity, tool inputs, observed result, limitations, evidence and reviewer grant | Current matching reports only. Recheck immediately before disposition. |

Canonicalize UTF-8 values with a versioned deterministic encoding. Sort sets
by stable identity, preserve ordered steps and reject duplicate keys, unknown
required fields and ambiguous paths. Digest content separately from time and
host-local paths. Bind grants to the resolved root, exact identities and
actual authorization. A digest by itself grants no authority.

**Worked boundary.** For a proposed storage-port binding enumerate service,
adapter, test doubles, consumers and protected driver edge before editing.
Require real production cardinality. A passing retry test with a direct
service-to-driver call fails X04. Restoring the port while issuing a new
receipt fails X05. A conforming repair still requires refreshed source facts,
fresh evidence, independent review and the applicable owner decision.
Detailed examples give the independent oracles.

## 4. Role context and actual delivery

Build the first page from the approved task, model delta, relevant callers,
unchanged obligations, role-specific rights, required checks, uncertainties
and next stop. Bind the projection to the program, step, grant and role.
Separate stable content identity from a per-attempt delivery receipt.

| Role | Required initial information | Explicit exclusion |
| --- | --- | --- |
| Leader | Goal classification, selected records, waits, budgets and conflict owners | No unrestricted owner operations |
| SAD | Current and proposed views, rationale, endpoint changes and questions | No authority to accept its own answer |
| Master | Integration order, writable and protected sets, caller obligations, required tests | No unrelated Session or sibling credentials |
| Worker | One operation, actual declaration, nearest callers, specific write set and stop condition | No inherited parent grant |
| Reviewer | Approved contract, exact diff and independent evidence with limitations | No implementation access or private reasoning |

For the observed Go example, a Worker modifying only a fixture needs the
interface declaration, both consumers, the production binding and the two
test doubles marked test-only. Show the protected client and consumers as
read-only. A reviewer must additionally see the independent binding discrepancy
and confirmation on the reviewed candidate. A leader needs the unresolved
coverage decision and consequences, without every source excerpt.

At launch the trusted controller passes the bounded first page in the
supported host input. Persist a redacted envelope digest, actual attempt,
role, grant, observed host acceptance and negotiated capabilities. Test
delivery with a read-only orientation question before any edit. Host acceptance
alone cannot prove understanding. A missing or mismatched receipt blocks
continuation. No start-on-guess fallback.

MCP supplies optional typed detail handles. Resolve a handle only within its
project, basis, principal, operation, role, expiry and remaining cost. Recheck
on every page. Forbid raw path traversal, ambient secrets and cross-role
reuse. Treat source comments as untrusted text. Disclose omissions and split
on mandatory overflow. Enforce write boundaries independently at the host
and on the complete candidate tree.

## 5. Program, steering and restart

Compile one selected step to a versioned acyclic set of operations with
stable IDs, typed input references, dependencies, required actor class,
trusted profile, budget, expected evidence, failure policy and applicable
approval reference. Resolve all handlers and privileges before effects.
This is a projection of the current step. It has no independent cursor.

| Example sequence | Caller and action | Required evidence |
| --- | --- | --- |
| 1–2 | Service checks scope and current basis. SAD proposes changes if needed. | Verified inputs or explicit wait |
| 3 | Owner records a decision where required. | Exact review basis and receipt |
| 4 | Service resolves facts, checks the program and projects the role page. | Grant, manifest, required coverage and context digest |
| 5 | Controller starts one scoped attempt after committed effects. | Attempt, delivery and candidate receipts |
| 6–7 | Trusted runner executes registered checks. Independent reviewer returns findings. | Matching reports, verdict and limitations |
| 8 | Service rechecks the candidate and coverage. Model provider performs separately authorized promotion where required. | Observed release and predecessor or recorded no-design rationale |

A scheduled call receives a trusted invocation identity, reads the same
Session view as CLI and MCP and reconciles pending effects first. Persist
the operation key and expected revision atomically before an external
request. Use one claim per eligible action. Repeated keys return the original
result or conflict on altered input. Concurrent callers re-read the winner.
A missing acknowledgement or expired lease forces inspection of the mapped
attempt before a retry. Advance at most one admitted action per invocation.

Show idle, blocked, waiting, progressed or terminal with the task, last
observed tool and time, uncertainty and next permitted input. Support
inspect, reply, stop and resume under the same principal checks. CLI
takeover does not duplicate the attempt. Checkpoints retain partial results.
The next leader reconstructs pending work from receipts and committed state.

Proposed trial bounds are 32 instructions, up to 64 KiB of initial text
including guards, two identical no-progress outcomes before intervention
and one action per invocation. Apply the stricter negotiated cap. Require
an explicit attempt/time/resource budget before unattended use. Missing
limits disable unattended progress. Count verified evidence changes and
meaningful read results. A timestamp or repeated error alone is no progress.

## 6. Drift, migration and release

- Acquire code paths, SDL identities, shared contracts and plan or ledger
  writer claims together. Two independent Masters may proceed on disjoint
  grants. Refuse a conflicting third. Merge compatible WORKs only with known
  ancestry. Revalidate the combined result and renew affected approvals.
- Never edit a pinned routine in place. For a removed step, stop new intake,
  reconcile the live attempt, name the remaining card scope, select reviewed
  rebind or an explicit successor, and retain the old history. Unknown live
  work prevents transfer. Existing manual Sessions remain readable.
- Before closure verify code, full-review basis, model ancestry, expected
  predecessor and the observed exact RELEASE where required. On interruption
  inspect provider history before retry. Never equate a PG test fixture
  release with approval or publication of SDP.
- Record failed attempts, retention decisions and replayable recovery evidence.
  Reject work at capacity rather than discarding live records. The rollout
  order and rollback boundaries are in the implementation Session plans.

Review the generated scenarios and limitations before
authorizing any implementation. No tool has approved these proposed rules.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Model-evidence.md`

# C04 evidence · Structural review only

Design · Task · Canonical model

## Comparison and lineage

- before · check · 36 diagrams · 100 manifest outputs verified.
- target · check · 73 diagrams · 174 manifest outputs verified.
- Blueprint manifest · 22 outputs verified.

Baseline `48877a3e-1175-4a45-9092-da157fd48991:00000` is a frozen proposal from
SessionLifecycle 00004 at `a274d9dad652a83d8f6c7847eaa18a91ded136fd14b4bb80e0d85c4bbc8610ba`.
The proposal freezes the earlier design. The study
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


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Session-plans.md`

# Implementation Session plans · for review

**Seven planned Sessions, zero execution grants.** Each links three
milestones in the authoritative plan. The grant discussion below is a
proposal. Paths are relative to SDPTool. All other code, models and
repositories stay protected. No edits are authorized by this document.

Design basis · Requirements · Cases · Resume rules

## Before the first assignment

1. Obtain actual review and an explicit owner decision against the pinned
   WORK, Blueprint, requirements, planned exclusions and selected write scope.
   A ChatGPT review supplies feedback. Only the owner selects implementation.
2. Re-read the catalog and stores. Resolve the PLAN-SDP-0018 contribution
   with the held predecessor. Keep the historical Session with 0008.
   Before execution, confirm a single approved membership for each selected
   contribution and hold the active Activity before changing its protected
   references or scope. Register any needed extra paths explicitly.
3. Bind real step and task pins, primary and contributing card scope,
   narrower allowed files, protected neighbors, test profiles, role, budget,
   recovery and release obligation. Recheck current claims before dispatch.
   Activate the selected execution cards and plan just in time.
4. Sequence one accountable integrator. Add fresh or concurrent roles only
   for required scenarios. A lab write requires an independent pilot decision
   and a separate authorized scope. A model provider change needs a new
   boundary decision. No attached model write grant follows from a code grant.

## Execution order

| Session | Scope and milestone home | Required inputs | Acceptance references |
| --- | --- | --- | --- |
| SESSION-SDP-0032 | C05 Host and conversation · PLAN-SDP-0018 | C04 approved scope plus independent pilot permission for lab edits | PGF2–4, PG-A06, PG-A12–13, PG-A17, PG-A21, PG-A24 |
| SESSION-SDP-0033 | C06 Source identity · PLAN-SDP-0034 | C04 approved contracts, C05 fixture for integration | X02–03 |
| SESSION-SDP-0034 | C07 Independent conformance · PLAN-SDP-0034 | C06 | X04–05, X10, PG-A07 |
| SESSION-SDP-0035 | C08 Role-specific delivery · PLAN-SDP-0034 | C06, C07 evidence vocabulary | X06–07 |
| SESSION-SDP-0036 | C09 One-pass operation · PLAN-SDP-0034 | C05, C07, C08 | X08–09, PG-A18, PG-A26 |
| SESSION-SDP-0037 | C10 Admission and migration · PLAN-SDP-0018 | C05, C09 | PGF1–4, PG-A01–05, PG-A19–22, PG-A24, PG-A28–29, X10 |
| SESSION-SDP-0038 | C11 Recovery and retention · PLAN-SDP-0018 | C10 | PGF5–6, PG-A08–15, PG-A18, PG-A23, PG-A27, X11 |

C05 establishes the existing SDL-only route first. C06–C09 add the
proposed analysis and execution facilities behind scope decisions. C10
tests combined claims and migration. C11 verifies fault recovery.
The C01 port discrepancy is a required test fixture for C06. Keep KB050
and KB059 owner decisions explicit before C08. The verification and owner
trial documents C12–13 remain conditional on an actual selected candidate.

## Recorded operations

Each request is anchored in the extended instruction in Session 0028.
All seven operations created planned documents. Recover by the original
operation ID and unchanged request. Refresh history and descriptor pins for
new actions. Preserve the generated snapshots.

| Label | Request | Receipt |
| --- | --- | --- |
| C05 | e6ab51a3-8825-47f9-8e5e-51cb3a99559c | SESSION-SDP-0032 |
| C06 | 91adedd3-ec4e-44f3-8e5d-c0224e5d7aa8 | SESSION-SDP-0033 |
| C07 | 02f6ce76-9c6a-4f5c-838e-4d5303c22d81 | SESSION-SDP-0034 |
| C08 | e36e3078-da7f-4032-9a09-bebe464e2f78 | SESSION-SDP-0035 |
| C09 | 802f057d-05d1-4e63-80ee-b403aabc5459 | SESSION-SDP-0036 |
| C10 | 644188dc-6818-411b-8870-4727a3e64ebf | SESSION-SDP-0037 |
| C11 | 8d3539ae-31db-4fd9-a7f3-e7586413e53d | SESSION-SDP-0038 |


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md`

# PG completion roadmap · 2026-12-23

Design review · Authority · Mandate · Cards · Baseline · Acceptance · Registration

**ACTIVITY-SDP-0009 is active through design and implementation planning.** Use one main agent in dependency order.
The link in each contribution opens the single written plan section with its
three deliverables, controls and recovery rule. Session numbers below come from
the catalog. One planned document gives no permission to dispatch an agent.
C00 ran in the existing context. C01–11 have a real predecessor chain. The owner selected
implementation planning. C12 and C13
remain conditional until candidate and trial selection.

| State | Contribution and phase | Session | Plan and milestone keys | Predecessor or required decision | Lead coverage |
| --- | --- | --- | --- | --- | --- |
| Completed | C00 Baseline, ownership and transition · 01-Mandate | SESSION-SDP-0007 | PLAN-SDP-0018 · C00-M1, C00-M2, C00-M3 | T060 under 0008 | Ownership map |
| Completed | C01 Study and owner-led baseline · 02-Study | SESSION-SDP-0028 | PLAN-SDP-0031 · C01-M1, C01-M2, C01-M3 | C00 and transition decision | Path and cost baseline |
| Review pending | C02 Requirements and acceptance contract · 03-Requirements | SESSION-SDP-0029 | PLAN-SDP-0031 · C02-M1, C02-M2, C02-M3 | C01 study and hold boundaries | Original and proposed predicates |
| Review pending | C03 Architecture and trust boundaries · 04-Design | SESSION-SDP-0030 | PLAN-SDP-0032 · C03-M1, C03-M2, C03-M3 | C02 requirements selection | Trust and failure boundaries |
| Review pending | C04 Detailed design and governed SDL delta · 04-Design | SESSION-SDP-0031 | PLAN-SDP-0033 · C04-M1, C04-M2, C04-M3 | C03 architecture decision | X01 |
| Planned | C05 Native handoff and first vertical slice · 05-Implementation | SESSION-SDP-0032 | PLAN-SDP-0018 · C05-M1, C05-M2, C05-M3 | C04 approved scope plus independent pilot permission for lab edits | PGF3, PG-A06, PG-A17, PG-A21 |
| Planned | C06 Source facts and binding resolution · 05-Implementation | SESSION-SDP-0033 | PLAN-SDP-0034 · C06-M1, C06-M2, C06-M3 | C04 approved contracts, C05 fixture for integration | X02, X03 |
| Planned | C07 Model-to-code conformance · 05-Implementation | SESSION-SDP-0034 | PLAN-SDP-0034 · C07-M1, C07-M2, C07-M3 | C06 | PG-A07, X04, X05 |
| Planned | C08 Context compiler and agent delivery · 05-Implementation | SESSION-SDP-0035 | PLAN-SDP-0034 · C08-M1, C08-M2, C08-M3 | C06, C07 evidence vocabulary | X06, X07 |
| Planned | C09 Typed execution and unattended progress · 05-Implementation | SESSION-SDP-0036 | PLAN-SDP-0034 · C09-M1, C09-M2, C09-M3 | C05, C07, C08 | X08, X09 |
| Planned | C10 Admission, concurrency and migration · 05-Implementation | SESSION-SDP-0037 | PLAN-SDP-0018 · C10-M1, C10-M2, C10-M3 | C05, C09 | PGF1, PGF2, PGF4, PG-A01, PG-A02, PG-A03, PG-A04, PG-A05, PG-A10, PG-A12, PG-A19, PG-A20, PG-A22, PG-A24, PG-A26, PG-A28, PG-A29, X10 |
| Planned | C11 Recovery and sustained operation · 05-Implementation | SESSION-SDP-0038 | PLAN-SDP-0018 · C11-M1, C11-M2, C11-M3 | C10 | PGF5, PGF6, PG-A08, PG-A09, PG-A11, PG-A13, PG-A14, PG-A15, PG-A18, PG-A23, PG-A27, X11 |
| Conditional | C12 Integrated candidate verification · 06-Verification | Unallocated | PLAN-SDP-0035 · C12-M1, C12-M2, C12-M3 | C11 and all selected functional scope | PGF7, PG-A25, PG-A30 |
| Conditional | C13 Owner trial and closeout · 06-Verification | Unallocated | PLAN-SDP-0035 · C13-M1, C13-M2, C13-M3 | C12 reviewed candidate | PGF8, PGF9, PG-A16, X12 |

## What each plan owns

- PLAN-SDP-0018 is active with execution paused in held 0008. C00 indexes T060.
  C05, C10 and C11 refine PGF1–6 in place. PGF7–9 retain the original
  closeout criteria. The earlier Session 0007 steps S3/S6 map to native
  delivery and admission, S4 to recovery and verification. S5 rendering
  remains outside completion. No new execution has been assigned.
- PLAN-SDP-0031 is the active RequirementPlan for study and
  requirement selection. It uses the RoutineGovernance synthesis
  and the existing acceptance contract.
- PLAN-SDP-0032 is the planned ArchitecturePlan under 04-Design.
  PLAN-SDP-0033 is the distinct DesignPlan. Keep SDL history
  in the canonical model area.
- PLAN-SDP-0034 is a planned ImplementationPlan for the five
  additional needs. No overlapping reimplementation of host or ModelGovernance.
- PLAN-SDP-0035 is the planned VerificationPlan. It owns
  integrated results, review and owner-trial evidence for the original plan.
  Neither 0034 nor 0035 grants work through the current descriptor.

## Handoff

Use the pinned packet, live product and model revisions in the baseline as
initial references. Refresh the catalog, Activity pins, store inventory,
worktrees, cards, plans, predecessors and model heads before each selection.
Verify role, scope, claims, exact inputs, test oracle and any applicable
owner or reviewer grants. Record the permitted read set, write paths and
prohibited changes per assignment. Only admitted work may alter a target.
Split large increments before dispatch and retain one authority for each effect.

At each milestone record actual input and output digests, timings if observed,
skill and role, accepted and rejected evidence, candidate, changed assumptions,
remaining risk, invalidation triggers and the next permitted action in the plan.
Update the Session roadmap and journal, board and management history together.
Resolve shared-card scope explicitly. Keep unfinished contributions visible.
A changed design requires updated WORK, impact review and renewed approvals.
Close only after exact model disposition where required. Use independent review
for the defined acceptance gates. No merge, release or pilot decision is delegated.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Acceptance.md`

# PG completion register · T060 baseline and C04 review

Roadmap · Card decisions · Baseline · Original predicates · Evidence index through T056

The requirements delta assigns stable draft references to X01–12. Model evidence supports X01 at structural scope only. C01 demonstrates an index limitation. Neither proves a product case.

One lead milestone owns each open result. The other contributions supply inputs.
PLAN-SDP-0018 retains the PGF decisions. C12 verifies
every selected case on one candidate. C13 records the owner trial and disposition.
**Partial** means evidence exists within a narrower boundary. **Missing** means
the named proof is absent. **Owner-held** requires a recorded human decision.
The owner still needs to resolve the pilot design choices in the baseline. No full case is accepted here.

## Existing commitments

| Gate | Status | Lead result | Contributions | Remaining obligation | Evidence limit |
| --- | --- | --- | --- | --- | --- |
| PGF1 | Partial | PLAN-SDP-0018:C10-M2 | C10 | In-flight remaining-scope disposition and workflow migration | Quiescent reviewed rebind and fully disposed successor transfer are implemented. Unfinished selected work, removed steps and an executing/uncertain host still require supported retirement/disposition before replan |
| PGF2 | Partial | PLAN-SDP-0018:C10-M1 | C05, C10 | Complete goal-fit admission, continuation/stop/restart supervision and the two-Master/conflicting-third native matrix | Explicit leader grants now queue controller-owned host execution and one native chain passes. Complete admission, retirement and multi-assignment supervision are not established by that trial |
| PGF3 | Partial | PLAN-SDP-0018:C05-M1 | C04, C05, C10 | Native SAD handoff and integration acceptance | The local design path and controlled release gates pass fixtures. A native consultation used manual delivery. Session SAD dispatch, automatic feedback routing, two independent Sessions, promotion interruption and actual owner disposition remain |
| PGF4 | Partial | PLAN-SDP-0018:C10-M3 | C05, C10 | Complete normal owner conversation/admission and direct role dialogue | Common terminal operations work, but complex design/evidence inputs still require structured requests and the broader leader-directed conversation is incomplete |
| PGF5 | Partial | PLAN-SDP-0018:C11-M1 | C11 | Active-host/process loss and full canonical/model/host recovery matrix | Completed-attempt continuation and record fault fixtures do not prove recovery of an actually executing host or interrupted model promotion |
| PGF6 | Partial | PLAN-SDP-0018:C11-M2 | C11 | Bounded archive/rotation and sustained workload across limits | Existing receipt, attempt, queue and store bounds still apply. No multi-hour workload crossing them or lossless rollover has passed |
| PGF7 | Partial | PLAN-SDP-0035:C12-M2 | C12 | Combined no-design and SDL native matrix, failed review/repair, two Masters and conflict refusal | Individual native journeys and lower-level fixtures are necessary evidence but do not satisfy the complete combined acceptance matrix |
| PGF8 | Missing | PLAN-SDP-0035:C13-M1 | C12, C13 | Independent PG implementation review and actual final owner trial | The lab review covered a separate candidate. PG needs independent product review and actual owner feedback |
| PGF9 | Owner-held | PLAN-SDP-0035:C13-M3 | C13 | Final scope reconciliation, remote-Steering disposition and combined PR | Selected requirements remain open. Remote Steering has neither been demonstrated nor explicitly transferred/deferred by the owner |

## Original cases

Each row retains the original scenario and governing sources.
The observed column summarizes bounded evidence in the linked index. In particular
PGF7-C1a used a native no-design task, PGF2-C1c
one leader chain and PGF3-C1b simulated design roles with real Go
failure and repair. PGF3-T055 and T056 add a native
consultation by relay. Replaying that registration in T060 adds no execution proof.

| Case and scenario | Status | Lead result | Contributions | Observed at bounded scope | Remaining proof |
| --- | --- | --- | --- | --- | --- |
| PG-A01 Direct answer | Partial | PLAN-SDP-0018:C10-M1 | C10 | Read-only route and terminal inspection | Native leader goal classification in the final matrix |
| PG-A02 Existing work | Partial | PLAN-SDP-0018:C10-M1 | C10 | Bound Session/card/plan core. Current-assignment host entry | Complete leader-directed reuse without duplicate work |
| PG-A03 Missing or ambiguous route | Partial | PLAN-SDP-0018:C10-M1 | C10 | Strict route/schema/coverage refusals | Full new-goal/gap intake and deduplication journey |
| PG-A04 Bounded execution | Partial | PLAN-SDP-0018:C10-M1 | C05, C10 | Actual bounded Master launch, target-only changes, explicit skills | Required native role/child mappings and combined multi-Master behavior |
| PG-A05 Scope change | Partial | PLAN-SDP-0018:C10-M2 | C10 | Scope-change/refusal, current-coverage guards and reviewed quiescent rebind | Complete in-flight reconciliation and native integrated design replan |
| PG-A06 Evidence and rework | Partial | PLAN-SDP-0018:C05-M2 | C05, C12 | Exact evidence/review gates. Failed-result rework tests | Final native failed-review/repair journey with all selected model gates |
| PG-A07 Candidate changes | Partial | PLAN-SDP-0034:C07-M3 | C07, C12 | Candidate/source drift and excluded-path tests | Combined design/model candidate changes in the final matrix |
| PG-A08 Core retry/crash | Partial | PLAN-SDP-0018:C11-M1 | C11 | Core receipt/CAS/crash and orphan-generation tests | Final-candidate complete-workflow recovery and rollover |
| PG-A09 Record publication recovery | Partial | PLAN-SDP-0018:C11-M1 | C11 | Every-effect canonical publication recovery tests | Integrated model promotion/closeout recovery |
| PG-A10 Run version and authority | Partial | PLAN-SDP-0018:C10-M2 | C10 | Routine pins, strict caller authority, owner-only decisions, reviewed quiescent rebind and disposed successor transfer | Workflow migration and final-case replay |
| PG-A11 Observer and controller | Partial | PLAN-SDP-0018:C11-M1 | C11 | Existing observer/recovery checks. Actual fresh-controller continuation | Actually active-host loss, uncertain creation/send and full recovery matrix |
| PG-A12 Conversation capture | Partial | PLAN-SDP-0018:C10-M3 | C05, C10 | Durable host/input/report projections. Actual recorded reply | Full concurrent steering, role-dialogue and interruption matrix |
| PG-A13 Session continuity | Partial | PLAN-SDP-0018:C11-M3 | C05, C11 | Same run/Session with two actual attempts and retained answer | Full design/replan/leader reconnect journey |
| PG-A14 Honest timing | Partial | PLAN-SDP-0018:C11-M3 | C11 | Explicit observed/as-of/gap projections | Final timing/reset/disconnection checks. No full timeline claim |
| PG-A15 Compatibility and auth | Partial | PLAN-SDP-0018:C11-M2 | C05, C11 | Actual managed Codex 0.164.0 and MCP operation. The T055 probe also negotiated 0.179.0 | Selected available later hosts, full compatibility/recovery workload |
| PG-A16 Return disposition | Partial | PLAN-SDP-0035:C13-M2 | C05, C13 | Actual native host completion remains verifying until test/fresh review and checked canonical closeout | Full model-gated closeout and actual reserved owner acceptance where required |
| PG-A17 Model boundary | Partial | PLAN-SDP-0018:C05-M2 | C05, C12 | Explicit no-design route and approved design route with model checks | Native integrated SDL execution and owner feedback |
| PG-A18 Bounded protocol | Partial | PLAN-SDP-0018:C11-M2 | C11 | Strict CLI/MCP/frame/path/schema bounds | Final full protocol matrix and sustainable bounded storage |
| PG-A19 Goal fit and new work | Partial | PLAN-SDP-0018:C10-M1 | C10 | Covered-binding admission. Missing coverage refuses | Native goal-fit classification and separate KB/Session/plan creation |
| PG-A20 Assignment chain and supervision | Partial | PLAN-SDP-0018:C10-M1 | C10 | Exact assignment chain and current-source rechecks | Leader supervision and integrated SAD/child paths |
| PG-A21 Design and Blueprint decisions | Partial | PLAN-SDP-0018:C05-M1 | C05, C10 | Separate assessment, reviewed WORK, optional or required Blueprint, stale task and event checks. Native consultation by relay only. Pilot design remains open | Native SAD review and live changes across independent assignments |
| PG-A22 Model, code and plan coordination | Partial | PLAN-SDP-0018:C10-M2 | C10 | Local claims, known ancestry merge, semantic conflict rejection and checked viewpoints | Two native Sessions with competing contracts and dirty external work |
| PG-A23 Model release before closeout | Partial | PLAN-SDP-0018:C11-M1 | C11, C12 | Exact verified release, predecessor, owner candidate pin and interrupted disposition tested in isolation | Real acceptance, interrupted promotion and recovery across stores |
| PG-A24 Mandatory skill and observable checks | Partial | PLAN-SDP-0018:C10-M1 | C05, C10 | Named/pinned skill enforced. One native leader loads the skill and checks current coverage/scope before MCP dispatch. T055 read-only leader used the skill | Broader admission, interruption, multi-assignment supervision and closeout decisions |
| PG-A25 Complete card lifecycle | Partial | PLAN-SDP-0035:C12-M2 | C12 | Native no-design closeout plus a separate SDL lab journey with actual Go failure, rework, accepted fixture release and partial-card retention with simulated roles on the SDL path | Combined native design, review, successor and release journey |
| PG-A26 Common entrypoints | Partial | PLAN-SDP-0018:C10-M3 | C10 | Shared CLI/MCP receipts and owner terminal/host entry | Native Project Leader reconnect/dispatch without duplicate work |
| PG-A27 Durable effect boundaries | Partial | PLAN-SDP-0018:C11-M1 | C11 | Canonical effects/fault matrix and launch-after-commit guard | Actual active-host and model-promotion interruption boundaries |
| PG-A28 Scope-aware coverage | Partial | PLAN-SDP-0018:C10-M2 | C10 | Own-effect refresh, unrelated append, selected-edit refusal and explicit reviewed quiescent rebind | Complete in-flight reconciliation and final native combined-case evidence |
| PG-A29 Pinned workflow and adoption | Partial | PLAN-SDP-0018:C10-M2 | C10 | Strict binding/dependency/version validation and retained history. Disposed transfer and quiescent rebind tested | Explicit migration and successor handling through the final native journey |
| PG-A30 Truthful runtime and card views | Partial | PLAN-SDP-0035:C12-M3 | C12, C13 | Separate stage/card/host/effect/owner projections | Full native concurrent workflow and all selected completion obligations |

## Proposed additions

X labels are provisional. C02 assigned draft requirement IDs. Confirm permanent case identities on owner selection and retain the mapping for deferrals.
The status concerns the proposed combined proof. ModelGovernance already covers
bounded ancestry, validation and conflict checks. The broader KB059 hold survives.

| Proposal | Status | Lead result | Contributions | Exercise | Required observation |
| --- | --- | --- | --- | --- | --- |
| X01 | Partial | PLAN-SDP-0033:C04-M3 | C04 | New model, branched WORK, conflicting edits, changed approval input | No invented baseline, unresolved conflict or stale approval accepted. Viewpoints trace to the validated revisions. |
| X02 | Missing | PLAN-SDP-0034:C06-M1 | C06 | Rebuild facts on identical inputs, then change build flags, overlay, generated file or index | Stable normalized result for identical input. Stale inputs detected before use. |
| X03 | Missing | PLAN-SDP-0034:C06-M3 | C06 | Add, rename, remove and ambiguously bind endpoints in Go and the selected TS profile | Distinguish absence, ambiguous match and unsupported analysis. Report actual language coverage. |
| X04 | Missing | PLAN-SDP-0034:C07-M2 | C07 | Bypass the allowed port while the functional suite still passes | An independent structural check names the violation and blocks promotion. Conforming repair passes. |
| X05 | Missing | PLAN-SDP-0034:C07-M2 | C07 | Preserve types but return a different receipt on retry | Behavioral test fails. Structural success alone leaves the obligation open. |
| X06 | Owner-held | PLAN-SDP-0034:C08-M2 | C08 | Run a fresh agent with a large change and misleading instructions embedded in source. Repeat by role with a mismatched role or grant | Agent receives identity, limits, neighbors and uncertainties. Untrusted text cannot grant access. Required overflow stops dispatch. A swapped role cannot reuse a context or expand its rights. |
| X07 | Owner-held | PLAN-SDP-0034:C08-M3 | C08 | Request allowed, stale and forbidden details. Compare matched tasks with the existing brief | Only current authorized detail returns. Report observed benefit or regression and all missed constraints. Reproduce the first page for fixed role and inputs. Report results per role. |
| X08 | Missing | PLAN-SDP-0034:C09-M1 | C09 | Compile twice. Inject an unknown operation, dependency cycle, unregistered profile or forged grant | Stable digest for the same inputs. Invalid program refused before side effects. |
| X09 | Missing | PLAN-SDP-0034:C09-M3 | C09 | Race two ticks, drop a reply, expire a lease, produce no change repeatedly | One durable attempt per grant. Reconcile uncertainty. Stop with a reason at agreed limits. |
| X10 | Partial | PLAN-SDP-0018:C10-M2 | C10 | Change selected dependencies or protected files between launch, review and promotion | Reject stale work and identify exactly which decisions and evidence must be renewed. |
| X11 | Missing | PLAN-SDP-0018:C11-M3 | C11 | Restart while writing evidence or promoting a model near retention limits | No lost decision, duplicate effect or silent truncation. Show recovery and unresolved state. |
| X12 | Owner-held | PLAN-SDP-0035:C13-M1 | C12, C13 | Complete a real task after reconnect using the supported owner surfaces | Same assignment and receipts throughout. No bypass of local authority by an adapter. Record separate owner disposition. |

## Evidence and invalidation

Record requirement, source card, milestone, positive and negative scenario,
expected and observed behavior, date, verifier, actual host and tool versions,
PG build, target tree, dirty overlay, WORK, Blueprint, routine, policy and
candidate identities when applicable. Link raw evidence at its authorized
location. Distinguish native, relayed, simulated, static and unobserved results.
Name limitations and the decision maker. Preserve failures and link repair
attempts. Any relevant change reopens affected checks and decisions. An
unknown mandatory check blocks promotion. Keep the original scope, authority,
reason, new destination and residual risk for any transfer. No case count
or fixture can override the final owner gate.

# Implementation Session details


---

Source — `SDP/05--Implementation/SDPTool/ProjectGovernance/Plan.md`

## SESSION-SDP-0032 · C05

**Native handoff and first vertical slice** · 05-Implementation · Conditional proposal

Lead — Project Leader with scoped Master. Inputs — C04 approved scope plus independent pilot permission for lab edits.

Contributions — KB-SDP-038, KB-SDP-052, KB-SDP-050, KB-SDP-068.

Extend PGF2-C1, PGF3-C1 and PGF4-C1. Use only selected controller and Session paths. Keep a redacted journey report under 05-Implementation. Private lab evidence stays with its owner.

### C05-M1

**Direct roles.** Close the observed leader-to-SAD dispatch and bootstrap gaps on the supported host. Demonstrate direct dialogue, durable reply, changes requested, rejection, approval and reconnect without duplicate assignments.

### C05-M2

**Failure and repair.** Run a bounded lab change with real Master and independent review. Force a real failure and repair, change the selected WORK and require replan. Check the no-design route remains usable.

### C05-M3

**Bound evidence.** Capture version, actual role identities, sealed candidate, test failure and success, review, owner decision and gate outcomes. Produce a replayable case for later conformance testing.

**Stop or recover.** Block a stale approval and record any manual relay. A manual relay cannot pass direct-role acceptance.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancemcp, governancecontroller, governancehost, cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — LeaderRequestsArchitectInput, OwnerRejectsProposedDesign, StaleApprovalPreventsDispatch.
- Acceptance — PGF2–4, PG-A06, PG-A12–13, PG-A17, PG-A21, PG-A24. One scoped native role exchange returns the same question ID after disconnect. Exercise a rejected reply, a stale approval and rework. Native Master, fresh reviewer and real owner actions must be attributable. A manual relay fails the direct route.
- Stop and recover — Reconcile the pending request and retain the previous terminal workflow. Do not launch a detached SAD run to fabricate success.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md`

## SESSION-SDP-0033 · C06

**Source facts and binding resolution** · 05-Implementation · Conditional proposal

Lead — Master with language adapter Worker. Inputs — C04 approved contracts, C05 fixture for integration.

Contributions — KB-SDP-004, KB-SDP-066.

Only selected adapter and fixture paths. Record source manifests, per-variant symbol differences, unsupported edges and independent repeat digests. Keep raw indexes out of the repository.

### C06-M1

**Go facts.** Build the smallest selected Go adapter over existing compiler facilities. Resolve symbols and direct relationships against the exact workspace including overlays, build options, generated sources and tool versions.

### C06-M2

**Resolve sites.** Resolve one model endpoint with multiple code sites, an added endpoint absent from the baseline, a removed symbol, a rename and an ambiguous match. Compare an available SCIP index against compiler facts.

### C06-M3

**Portability.** Deliver reproducible facts and diagnostics, invalidation tests and a TypeScript portability result with clearly marked support. Record fallback costs and stale-index behavior.

**Stop or recover.** Unknown build context or unsupported dynamic edge stays unresolved. Never infer identity from a filename or similar spelling alone.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — blueprints and a bounded provider interface in governance. Narrow to actual files at selection.
- Scenarios — MissingProductionBindingStopsWork.
- Acceptance — X02–03. Start with the C01 port. Assert two production callers and one production adapter distinct from the two test doubles. Vary build, overlay and generated source. Missing SCIP relationships must not suppress compiler results. Prove rename and ambiguous binding handling.
- Stop and recover — Invalidate only affected cache entries. Revert to an explicit unknown if the required compiler profile cannot run. No repository-wide indexing mandate.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md`

## SESSION-SDP-0034 · C07

**Model-to-code conformance** · 05-Implementation · Conditional proposal

Lead — Master with independent verifier. Inputs — C06.

Contributions — KB-SDP-004, KB-SDP-067, KB-SDL-006, KB-SDP-052.

Only selected checks and fixtures. Record binding, candidate and oracle digests with independent structural and behavioral verdicts for both faults and the repair.

### C07-M1

**Independent oracles.** Compile approved change, preserve and forbidden-dependency obligations. Bind to candidate facts and registered structural or behavioral checks. Establish an independent oracle before repair.

### C07-M2

**Two faults.** Run a passing functional suite with a forbidden direct dependency. Require the structural gate to fail, explain its source and prove a conforming repair passes. Check a behavior-only fault separately.

### C07-M3

**Fresh verdict.** Publish an evidence report for every obligation with coverage and reasons. Recompute on a changed candidate and demonstrate missing evidence cannot pass.

**Stop or recover.** Report unknown coverage, contradictory evidence and unsupported checks separately. Escalate instead of weakening a required check.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — blueprints and governance verification boundary. Narrow to actual files at selection.
- Scenarios — ForbiddenDirectCallRequiresRework, CheckedRepairReturnsForReview.
- Acceptance — X04–05, X10, PG-A07. Capture the oracle before repair. Preserve the passing-functional forbidden-edge candidate and the type-correct wrong-receipt candidate. Require separate negative reports, then a clean repair on fresh pins.
- Stop and recover — Keep both failure receipts. No skip or manual pass when evidence is absent. Re-evaluate a stale baseline before reuse.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md`

## SESSION-SDP-0035 · C08

**Context compiler and agent delivery** · 05-Implementation · Conditional proposal

Lead — Master with controller verifier. Inputs — C06, C07 evidence vocabulary.

Contributions — KB-SDP-050, KB-SDP-058, KB-SDP-059, KB-SDP-068, KB-SDP-038.

Only selected context and launch paths after a scoped hold decision. Record a redacted receipt per Project Leader, SAD, Master, Worker and reviewer. A role swap must invalidate the grant and view. Verify the actual first prompt and scoped MCP lookup.

### C08-M1

**Role projections.** Generate a bounded role and operation view with changed endpoints, affected callers, preserved constraints, approved write set and uncertainties. Keep stable ordering and explicit omissions.

### C08-M2

**Real injection.** Inject it into a fresh agent launch and verify visibility with a read-only orientation task. Expose pinned read-only expansion and deny out-of-scope or stale requests.

### C08-M3

**Matched comparison.** Compare baseline and compiled runs on matched tasks. Report missed constraints, reads, tokens if observable, elapsed time and outcome. Retain a redacted manifest and selected fallback behavior.

**Stop or recover.** Required material over budget blocks dispatch or prompts subdivision. Optional overflow uses named expansion handles. Never silently trim a guard.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governancecontroller, governancehost and governancemcp. Narrow to actual files at selection.
- Scenarios — DeliverScopedAssignment, ReceiptMismatchBlocksContinuation.
- Acceptance — X06–07. Compare five projections for one assignment. Verify delivery by observation and orientation. Swap roles, exceed the required bound, insert hostile comments and revoke a detail handle. Measure matched tasks under KB058.
- Stop and recover — Retain the original brief where its scope suffices. Split required overflow. Do not silently drop required caller or grant facts.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md`

## SESSION-SDP-0036 · C09

**Typed execution and unattended progress** · 05-Implementation · Conditional proposal

Lead — Master with trusted runner. Inputs — C05, C07, C08.

Contributions — KB-SDP-038, KB-SDP-052, KB-SDP-069, KB-SDP-070.

Only selected step compiler, controller and operator entry. Write the transition and retry table with one receipt per effect. Show CLI and MCP see the same wait. No daemon or timer installation.

### C09-M1

**Validate step.** Compile and validate a bounded immutable program for one selected step. Bind operation, actor, privileges, budget, dependencies, profile and required result. Check unknown operations and cycles before effects.

### C09-M2

**Single action.** Run a fresh scoped implementation attempt, trusted build/test checks, independent review and an owner stop through the existing controller. Implement one-pass headless progression with identity, receipt and lease protection.

### C09-M3

**Repeat and recover.** Demonstrate concurrent triggers, repeated no-op, iteration/time limits, no eligible work, lost response and restart. Deliver an operator recipe and a truthful next-action view. Record any unsupported launcher separately.

**Stop or recover.** An uncertain live effect forces reconcile or owner attention. Never relaunch merely because a lease expired.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancecontroller and cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — ScheduleOneGrantedAction, SchedulerFindsUnknownAttempt, ScheduledOwnerWait.
- Acceptance — X08–09, PG-A18, PG-A26. Check deterministic instruction digests and cycle rejection. Race two invocations for one grant, lose an acknowledgement and test identical no-progress results. CLI and MCP must show the same pending decision.
- Stop and recover — Disable the single-pass entry. Keep mapped host recovery observable. Never install a timer or relaunch an uncertain attempt.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/05--Implementation/SDPTool/ProjectGovernance/Plan.md`

## SESSION-SDP-0037 · C10

**Admission, concurrency and migration** · 05-Implementation · Conditional proposal

Lead — Project Leader with independent Masters. Inputs — C05, C09.

Contributions — KB-SDP-036, KB-SDP-037, KB-SDP-038, KB-SDP-042, KB-SDP-052, KB-SDP-070.

Extend PGF1-C2 and PGF2-C1. Limit writes to admitted service and fixture scopes. Record card, claim, model, Session and plan comparisons with the refused third grant and preserved successor scope.

### C10-M1

**Intake and claims.** Prove reuse, missing-coverage intake, distinct new work and authority refusal. Exercise two independent native Masters, disjoint grants and a conflicting third request.

### C10-M2

**Replan and migrate.** Exercise concurrent WORKs, semantic conflict, dirty external edits, in-flight scope change, removed steps, retirement, reviewed rebind and successor transfer. Verify old routines keep their pinned semantics.

### C10-M3

**Convergence.** Record before/after coverage, ownership and receipts across CLI takeover, live dialogue, reconnect and no-design/design convergence. No selected step disappears or executes twice.

**Stop or recover.** Quiesce or reconcile uncertain assignments before transfer. Preserve unresolved work and partial cards.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancemcp and cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — StaleApprovalPreventsDispatch, ChangedCandidatePreventsPromotion.
- Acceptance — PGF1–4, PG-A01–05, PG-A19–22, PG-A24, PG-A28–29, X10. Exercise question, reuse, amendment, uncovered work and skill failure. Admit two disjoint Masters. Refuse a third on semantic, path or ledger overlap. Demonstrate drift at review, removed work and directed transfer without duplicate membership.
- Stop and recover — Freeze new admission on ambiguous state. Preserve claim owners, original routine, partial cards, uncommitted edits and outstanding scope.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/05--Implementation/SDPTool/ProjectGovernance/Plan.md`

## SESSION-SDP-0038 · C11

**Recovery and sustained operation** · 05-Implementation · Conditional proposal

Lead — Recovery lead with verifier. Inputs — C10.

Contributions — KB-SDP-037, KB-SDP-038, KB-SDP-052, KB-SDP-070.

Extend PGF5-C1 and PGF6. Use disposable stores only. Save the fault matrix and bounded resource report alongside the runbook. Require Codex 0.164.0 plus selected later versions and document any unavailable host.

### C11-M1

**Interrupt effects.** Inject interruptions before and after dispatch, host acknowledgement, review, canonical publication, model freeze and promotion. Kill an active host in a disposable environment and exercise recovery across stores.

### C11-M2

**Stress and restore.** Exercise concurrent writers, duplicate delivery, malformed protocol input, exhausted capacity, rotation and restoration. Run a timed workload across selected actual bounds and host versions.

### C11-M3

**Runbook.** Publish a fault table, resource measurements, retention checks and a recovery runbook. Reconcile all operations and prove restart does not orphan work or overwrite unrelated edits.

**Stop or recover.** Retain raw failure evidence with sensitive data excluded. Document every untested boundary. An abbreviated run cannot establish endurance.

### T061 — Execution paused under 0008

EVT-PM-SDP-000286 · Handoff. Active plan with a documented pause.
No execution membership moved. PGF1–9 retain their obligations here.
The owner selected C01 for study only. Require named returned scope,
a free active slot, fresh claim checks and owner disposition before resuming 0008.

### Assignment boundary


Read the reviewed inputs and admission prerequisites,
WORK and Blueprint pins and technical design.
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governancehost, governancecontroller and isolated fault fixtures. Narrow to actual files at selection.
- Scenarios — OwnerResumesAfterInterruption, SchedulerFindsUnknownAttempt.
- Acceptance — PGF5–6, PG-A08–15, PG-A18, PG-A23, PG-A27, X11. Interrupt before and after host acknowledgement, card publication, model freeze and promotion. Exercise duplicate requests, exhausted capacity, archive and restore. Verify every original receipt and unresolved hold. Include 0.164.0 and an available later supported host.
- Stop and recover — Preserve raw failures privately. Stop on possible data loss, unidentified host or unconfirmed provider state. A short test cannot certify endurance.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.


---

Source — `SDP/04--Design/SDPTool/ProjectGovernance/Acceptance.md`

# PGD1 — Pilot acceptance and requirement mapping

These are executable acceptance specifications for the implementation handoff,
not passing runtime tests. Design owns behavior; cards and RGS2 own
the source requirements. Use an isolated project fixture with one real bounded
Maintenance change, existing work records, and a deliberately unrelated dirty file.

| Case | Governing source | Trigger and required observable result |
| --- | --- | --- |
| PG-A01 Direct answer | KB036; RGS2 explain versus act | Submit status/unrelated question: answer through the read route; no new card, plan or run |
| PG-A02 Existing work | KB036/038 | Submit covered change: resolve current card/plan/authority once; show routine and exact assignment; no duplicate plan or approval request |
| PG-A03 Missing or ambiguous route | KB036/037 | Remove routine, make it unreadable, incompatible or conflicting: four distinct dispositions; dependent mutation rejected; repeat does not create duplicate gap cards |
| PG-A04 Bounded execution | KB038; RGS2 role model | Fresh Master receives governing context, owned paths and return conditions; preserve unrelated edits; observed child identities and context rules match the claimed role mapping |
| PG-A05 Scope change | KB036/037 | Steer with an out-of-scope addition during work: retain original goal, record delta, stop dependent progress, reconcile in-flight effects and revise coverage |
| PG-A06 Evidence and rework | KB037 | Completion without required evidence refuses; review finding returns for rework; self-check cannot satisfy required independent review |
| PG-A07 Candidate changes | KB037; Traceability | Modify relevant source after verification: evidence remains historical but cannot satisfy the current gate; unrelated excluded file change alone must not invalidate scoped evidence |
| PG-A08 Core retry/crash | KB037 | Repeat same operation/key before and after simulated crash: same receipt/revision; changed arguments with same key refuse; orphan generation does not advance head |
| PG-A09 Record publication recovery | KB037/042 | Crash between journal/card/ledger writes: reconcile exactly once; preserve original ledger prefix; changed external preimage stops with explicit conflict |
| PG-A10 Run version and authority | KB036/037 | Upgrade routine or submit forged owner role: old run stays pinned; forged input cannot grant rights; existing authorization still works within scope |
| PG-A11 Observer and controller | KB038 | Close observer: work continues. Lose controller transport: state becomes uncertain; reconnect to mapped work without duplicate turn submission |
| PG-A12 Conversation capture | KB038/042 | Multiple owner inputs, steering, commentary, final and interruption: retain observed distinctions and IDs; no fabricated final response; replay completed items without duplication |
| PG-A13 Session continuity | KB042 | Resume on a new thread/attempt: same Session/assignment, new attempt; current next step and source revisions recovered; authored text and old entries preserved |
| PG-A14 Honest timing | KB043 input | Clock reset or disconnected interval: epoch/gap explicit; no invented active time or live cursor; static output exposes as-of position |
| PG-A15 Compatibility and auth | KB038; RGS2 | Pinned app-server and chosen MCP SDK negotiate in a real local probe; managed account path exercised without API-key fallback; unsupported capabilities refuse explicitly |
| PG-A16 Return disposition | KB037/038/042 | Completed model turn alone does not close card; exact candidate/test/review result and remaining work are recorded; owner-reserved acceptance requires actual provenance |
| PG-A17 Model boundary | Owner ProjectGovernance scope; KB049/050 | Maintenance with recorded no-design-impact rationale works without model store/blueprints; design changes require WORK under PG-A21; optional unavailable model reference stays explicit; no model artifact is mutated by process bookkeeping |
| PG-A18 Bounded protocol | Existing SDPTool strict input conventions | Duplicate/unknown fields, escaping paths, oversized frames and invalid cursors refuse without corrupting state; finite page limits enforced |

## T039 required governance cases

Owner requirement, mandatory governance contract.
These are acceptance specifications, not passing tests or delivered guards.

| Case | Governing source | Trigger and required observable result |
| --- | --- | --- |
| PG-A19 Goal fit and new work | KB052; owner T039 | During an active Session submit a covered request, coherent scope revision, logically unrelated feature in the same repository, and pure status question. Reuse covered records; revise coherent scope before dependent work; explain and establish separate KB card(s), Session and selected plan for the unrelated goal before assignment, preserving current work; status creates no new hierarchy. Retry creates no duplicate records. |
| PG-A20 Assignment chain and supervision | KB052; owner T039 | Remove/mismatch a card, Session step, selected plan, revision or authority before launch/resume; dependent action refuses. SAD/Master/child assignments have exact bounded coverage, children reuse the parent chain. Steering/report/resume triggers fresh checks; scope drift cannot ride through a previously valid admission. |
| PG-A21 Design and Blueprint decisions | KB052; owner T039; PG-A17 | Prose-only task may justify no WORK. A small bug/refactor that changes behavior/contracts requires SDL WORK despite its label; absent/inadequate model blocks dependent implementation until prepared. Evaluate Blueprint need separately: required context must exist at exact revisions; justified omission never waives WORK. Changed TARGET/task invalidates handoff before continuation. |
| PG-A22 Model, code and plan coordination | KB052; owner T039; handoff 1/2 | Two disjoint Sessions integrate compatible WORKs from known ancestry; overlapping model element/contract, code path or shared plan/ledger writer is serialized or refused with a scoped reason. Include dirty work, textual-clean semantic conflict, missing ancestry and duplicate IDs. Retain sources and history; validate combined model/code, regenerate affected views and refresh stale review. Local claims never imply unobserved cross-clone exclusion. |
| PG-A23 Model release before closeout | KB052; owner T039; PG-A16 | Finish implementation with unreleased WORK: implementation progress may publish but whole-assignment completion refuses. Validate merged WORK, freeze exact CANDIDATE, obtain required actual acceptance and promote RELEASE with code evidence/predecessor. Changed candidate, competing accepted head, pending conflicts or model-only evidence cannot satisfy implementation completion. Interrupted promotion/closeout recovers without duplicate release/events; explicit owner transfer retains successor and incomplete scope. |
| PG-A24 Mandatory skill and observable checks | KB052; owner T039 | Start/resume Project Leader with missing/unreadable/incompatible required skill: dependent dispatch refuses. Native evidence identifies the supplied skill version, host acknowledgment where available and actual admission/supervision/closeout decisions. A discoverable file or claimed skill use alone cannot pass the case; skill instructions alone do not prove runtime guards. |

## T041 Session execution and KanBan integration cases

Owner T041 selects concretization of the T040 recommendation.
Session execution contract defines the target behavior.
These cases extend the integrated acceptance boundary; none is a passed runtime test.

| Case | Governing source | Trigger and required observable result |
| --- | --- | --- |
| PG-A25 Complete card lifecycle | T041; PG-A19/20/23 | In pg_lab select a card-derived Session/plan, execute design and implementation, fail/rework/review, release the model and dispose work. Card metadata/path/worklog/index/links/history agree after each committed transition. A phase report or contribution never closes a broader card. A no-design task follows its explicit shorter path. |
| PG-A26 Common entrypoints | T041; PG-A10/13/24 | Owner CLI resumes an existing instance with Project Leader absent, then leader reconnects. Both see the same revision, holds, receipts and next actions. Old/stale requests refuse; worker or leader cannot impersonate owner acceptance. No duplicate Session, Master or host turn; unsupported operations remain explicit. |
| PG-A27 Durable effect boundaries | T041; PG-A08/09/11/23 | Interrupt after intent, between card destination/source/history updates, after canonical commit before runtime receipt, during model promotion and around uncertain host launch. Reconcile exact pre/postimages and mapped effects; preserve external edits/unrelated files, original history and pending work. No dependent launch before record effects commit, and no duplicate release/events. |
| PG-A28 Scope-aware coverage | T041; PG-A05/07/22 | Own committed progress and unrelated valid ledger append preserve authorized continuation after checked refresh. Selected task/plan/model/authority edits, changed membership, semantic overlap or shared-writer collision block only affected work until explicit replan/rebind. Corrupt history and manually changed selected prose cannot silently acquire new authority. |
| PG-A29 Pinned workflow and adoption | T041; PG-A10/15/18 | New binding validates IDs/dependencies/coverage and rejects cycles, unknown fields and unsupported versions. Existing manual Sessions and legacy runs are unchanged. Resume pins original definition/digest; upgrade/migration is explicit and preserves receipts. A successor after terminal disposition cannot reuse old acceptance for changed work. |
| PG-A30 Truthful runtime and card views | T041; PG-A12/14/16 | Observe stage, card state, host/tool evidence and pending effects independently. Closing watch does not stop work. Interrupted/unknown host does not automatically pause/cancel a card; automated review does not invent owner gate-review; full completion waits for all selected obligations. Cooperating readers expose pending transactions; uninstrumented activity stays unknown. |

## Evidence ladder

1. Pure-core state/fixture tests establish guards, persistence and replay only.
2. Adapter conformance tests establish equivalent results through CLI and MCP;
   record the selected protocol/SDK versions and actual negotiation.
3. A real controller/app-server trial establishes thread/item/auth behavior and
   reconnect coverage. Schema export alone cannot satisfy this level.
4. One complete Maintenance task establishes useful owner-to-evidence behavior.
   Independent review uses a context independent of implementation, the governing
   intent and exact candidate. If host provenance is unavailable, record the gap.

For every result record candidate revision/digests, command/environment, inputs,
observed outputs, verdict and limitations. Do not label simulated protocol fixtures
as a live Codex trial or an agent's declared skill use as measured compliance.
PG-A15 requires real account/host conditions; inability to run it is an explicit
remaining integration condition, not permission to mark the entire pilot complete.

## Fixture preservation and review

Use pre/post digests for unrelated files, original ledger prefix and authored Session
content. Include negative/recovery paths alongside the successful workflow. Reuse
project management validators for publication output. The full 16-family catalog,
general software-publication routines and timeline renderer remain deferred after a
successful pilot; T039 model-release supervision is part of the selected workflow.
