# C04 · One governed change from request to disposition

**Review draft.** [Requirements](../03-Requirements/Requirements.md) define
the expected results. [Architecture](Architecture.md) identifies the writers.
[Model evidence](Revision-evidence.md) pins the actual validated WORK. The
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

### Service routing table

B2 · PG-A01–05, 17, 19–22, 24 and 26. Authenticate before disclosing
records. [Leader skill checks](../../../../SDPTool/governance/session_leader.go#L12)
establish a bounded local identity and committed registration. Add a
per-coordination-turn receipt for the compatible skill, version, digest,
turn, selected routine and actual delivery. Require an observable routing
result. Discovery, a launch pin or agent assertion alone is insufficient.

| Owner input compared to active goals, scope, dependencies and acceptance | Service decision, evidence and stop |
| --- | --- |
| Pure status or explanation | Read authorized projection only. Return revision, holds and uncertainty without new work records. |
| Covered request, e.g. repeat the selected repair check | Show current card, Session, plan milestone, grant, role and next allowed action. Reuse exact chain without duplicate card, plan or consent. |
| Coherent amendment, e.g. a bug changes receipt semantics | Record delta and affected subjects. Fence affected work, reconcile attempts, revise card, Session and plan, refresh owner authority and design basis before dependent execution. |
| Distinct goal while a Master runs | Explain required KB card, Session and selected card-derived plan. Reuse another matching chain or prepare missing records only with coordination authority. Leave current assignment unchanged. Block new work until admitted. |
| Ambiguous fit or uncertain impact | Record the precise decision needed, show alternatives and hold dependent operations. Never infer wider scope from a repository name. |

Use one durable intake identity per project and source request with normalized
payload digest. Changed payload under the same key conflicts. Resolve repeated
equivalent submissions against open goal and contribution identity under the
record writer lock. If multiple candidates fit, ask. Compare preimages and
commit card state, worklog, index, links and ledger in one recoverable intent.
A repeated unrelated request after interrupted registration finds its original
card and completes only missing postconditions. Deduplicate routine gap cards
by subject, policy revision and failure class. Each child receives an explicit
subset of parent assignment, actions, paths, role, limits and expiry with
its own identity. Recheck both grants on continuation. Deny escalation.

- **Leader via MCP.** Require the leader check on every coordination turn,
  including reconnect and closeout. Record routine-missing, routine-unreadable,
  routine-incompatible or routine-conflict separately with source identity.
  Missing delivery or version mismatch blocks coordination. Record the reason
  and no agent action. A read-only diagnostic remains available to an
  authorized principal.
- **Owner CLI.** [ResumeSession](../../../../SDPTool/governance/session.go#L503)
  and [owner operations](../../../../SDPTool/governance/session_owner.go#L329)
  retain identity and revision checks. Permit direct takeover of an existing
  decision without a leader or leader impersonation. Return the same pending
  question, revision, receipt and next action. Refuse stale basis, missing
  required workflow routine or incorrect principal. Reconnecting leader
  refreshes before acting.
- **Timer, controller and child tools.** Observation only unless a specific
  operation is already admitted. Deny creation of authority, owner replies
  and out-of-grant mutations. A worker cannot acknowledge for another role.

Record impact and Blueprint need independently in the selected step.
A behavior-changing bug needs governed SDL WORK and reviewed delta before
implementation even if no separate Blueprint is needed. A missing model
is a prerequisite gap. Pure spelling maintenance with documented unchanged
contracts and no required handoff may proceed without a model store or
Blueprint. An optional unavailable reference stays explicit. Changed
behavior, uncertainty or a required missing Blueprint stops that route.

## 2. State and authority

This table refines the existing [Session design](../../../04--Design/SDPTool/ProjectGovernance/Session-Execution.md).
Conditions are checked by the Go service. The SDL scenarios illustrate
ordered interactions. Waits, host state, pending effects and CardState are
independent projections.

| Observation | Required guard and action | Stop or recovery |
| --- | --- | --- |
| Admission | Resolve selection, dependencies, ownership and compatible routine. Assess impact. | Block on missing skill, unknown impact, overlap or stale binding. |
| Design | SAD receives the question and authorized references. Return alternatives and validated WORK. The owner chooses approve, request changes or reject against the exact basis. | No vote by inference. A change request supersedes the old basis. Read-only consultation returns advice only. Any subsequent WORK edit needs its own grant. A rejection closes that proposal and preserves remaining scope. |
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
| Source manifest | Repository tree, overlay inventory, dependencies, generated sources, build roots, variant, normalized provider options and tool versions | Ordered normalized facts identified by digest. Never substitute a nearby checkout. |
| Site | Module, package, receiver, declaration kind, signature, location, variant and production or test role | Resolved, absent, ambiguous, stale or unsupported with reason. Surface uncovered callers. |
| Edge | Source and destination identities, relation, provider, scope and evidence | Distinguish direct, inferred and unknown. No claim of complete dynamic reachability. |
| Obligation | Rule ID, affected subject, baseline and target expectation, severity, check profile and evidence source | Pass, fail, unknown or conflicting. Required checks must pass individually. |
| Report | Basis, candidate, check identity, tool inputs, observed result, limitations, evidence and reviewer grant | Current matching reports only. Recheck immediately before disposition. |

Canonicalize UTF-8 values with a versioned deterministic encoding. Sort sets
by stable identity, preserve ordered steps and reject duplicate keys, unknown
required fields and ambiguous paths. Require a selected plan milestone to cover at least one complete card contribution.
Digest content separately from time and
host-local paths. Bind grants to the resolved root, exact identities and
actual authorization. A digest by itself grants no authority.

Use [SourceFacts/1 and the independent E1–E5 oracle](Analysis.md) for the binding and verdict contract.

**Worked boundary.** For a proposed storage-port binding enumerate service,
adapter, test doubles, consumers and protected driver edge before editing.
Require real production cardinality. A passing retry test with a direct
service-to-driver call fails X04. Restoring the port while issuing a new
receipt fails X05. A conforming repair still requires refreshed source facts,
fresh evidence, independent review and the applicable owner decision.
[Detailed examples](../02-Study/Examples.md) give the independent oracles.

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

Apply the [write broker and orientation contract](Supervision.md#enforcing-the-first-write).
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

Use the [shared C08/C09 example](Instruction.md) and [reservation protocol](Supervision.md#one-durable-effect).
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
including guards, two consecutive no-progress outcomes across restarts before intervention
and one action per invocation. Apply the stricter negotiated cap. Require
an explicit attempt/time/resource budget before unattended use. Missing
limits disable unattended progress. Count verified evidence changes and
meaningful read results. A timestamp or repeated error alone is no progress.

## 6. Drift, migration and release

- Reserve code, SDL, shared contracts and plan contributions for the assignment.
  Serialize short ledger writes at publication. Two independent Masters may proceed on disjoint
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

Review the [generated scenarios and limitations](Revision-evidence.md) before
authorizing any implementation. No tool has approved these proposed rules.

## 7. Publication and validity

B7 · [rebind preimages](../../../../SDPTool/governance/session_rebind.go#L211)
and [result preparation](../../../../SDPTool/governance/session_result.go#L43)
supply anchors for selected inputs. Keep two comparisons.

1. Inventory the whole candidate, including new, ignored material inputs,
   links, generated files, renames, deletions and recorded external edits.
   Check provenance against protection and actual grants. Quarantine an
   unauthorized edit even if it does not affect a test. Preserve external
   work. Unknown attribution requires reconciliation.
2. For each result pin the selected code and transitive inputs, build and
   coverage inventory, oracle, policy, model, contract, authority, acceptance
   and review scope. A valid unrelated ledger append with preserved prefix
   or independently attributed excluded file change permits checked refresh.
   Rebind a still-valid result to the new inventory with a receipt recording
   equality of its dependency set. Never rewrite its original digest. A
   protected neighbor change, new caller, changed root or selected prose
   invalidates dependent outcomes and approvals. Recheck the full review
   when its scope changes. Unknown dependency impact prevents reuse.

Hold long-lived assignment claims on specific code, model identities, semantic
contracts and selected plan sections. A shared ledger is a short serialized
write target. Two disjoint Masters can work concurrently. A third touching
either contract waits. Serialize publication by project and canonical
destination, lock in stable order, re-read preimages and authorize the
actual write under the same lock. Retry only an unchanged intent. Rebase
compatible WORKs from proven ancestry, revalidate merged views and refresh
affected decisions. Unknown ancestry or semantic conflict stops integration.

Freeze CANDIDATE from the clean checked WORK after implementation. Bind
the code digest, model candidate, reports, independent review, required
owner approval and intended predecessor before allowing RELEASE. Preserve
the initial-baseline decision explicitly when no release exists.
[Freeze](../../../../SDPTool/model/frozen.go#L144) already locks the model
area, checks candidate ancestry against latest and rechecks the input tree
during publication. [CheckPromotion](../../../../SDPTool/model/promotion.go#L41)
and [Session disposition](../../../../SDPTool/governance/session_model.go#L148)
inspect promotion evidence. Reuse this guard. Verify expected predecessor
equals candidate base and selected evidence before calling it. Require one
authoritative release area and writers respecting the same lock. A separate
checkout or unverifiable provider cannot issue a competing release.

Example with A and B based on R0. A wins under lock. B must fail on R1
inside the provider even if both prechecks saw R0. Record conflict, reconcile
and rebase before a new approval. Persist a unique promotion intent and
reserved target version first. After a crash following RELEASE and before
board updates, inspect immutable history by exact candidate, predecessor,
target and evidence. Match the observed effect once. A mismatch or ambiguous
result stops. On proven absence only the original authorized intent may run.
Apply pending card and ledger postconditions under the canonical writer,
checking event identity and original bytes. If already present, recover
the receipt. If partial, complete missing effects only. A conflicting external
edit stops repair. Keep any shared card open for its remaining contributions.

## Optional exchange and model impact

The [connector handoff](SDPHub.md) is an external adapter proposal.
Use the current [review comparison](Revision-evidence.md) unchanged.
SessionLifecycle `29973936-d34d-4751-b15a-66c2d0f64a2b:00006`
and Blueprint `39ac0d6553d234cae76916d7eb2a69df8913d1e32d35bfd3db765cc1bd488c5c`
still describe the local path. Report projection does not change a
SessionCoordinator transition, a delivery message, the host attempt or
the write fence. No Hub call is added to the [supervision loop](Supervision.md).
No new approval or regenerated comparison is claimed.

**Proposed delta before connector implementation.** SDPTool owns the
[command and service responsibility model](../../../SDL/ProjectGovernance/SDPTool/ArchitectureMigration/README.md).
Select a governed connector WORK under that system with explicit ancestry
or a declared first baseline. Model CommandLineAdapter → ProjectFacade
for local selection, protected pairing and link status in SdpToolHost,
a private device/registration adapter, and ControllerProcess → optional
outbound exchange → external SDPHub for scoped observation and receipts.
Show unlinked bypass, unavailable and incompatible results, enrollment,
retry, disconnect fencing and stale refusal. Keep mailbox storage and
web behavior in the other system. No provider implementation is implied.
This extends the current Activity's model scope and needs separate
selection before any such write.

**Additional delta for direct action.** If a remote answer can mutate
PG without fresh local input, first revise SessionWorkflow under its
model owner. Model the trusted principal verifier, exact question,
binding, revision and authorization, refusal, single disposition and
receipt recovery. Do not repurpose ExternalOwnerCli or an agent grant.
For either delta, validate affected WORK, regenerate views and Blueprint,
review changed inputs anew, and require applicable integration and release
evidence. These proposals have no inherited approval.
