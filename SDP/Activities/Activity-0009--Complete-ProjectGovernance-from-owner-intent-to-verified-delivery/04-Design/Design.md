# C04 · One governed change from request to disposition

**Review draft.** [Requirements](../03-Requirements/Requirements.md) define
the expected results. [Architecture](Architecture.md) identifies the writers.
[Model evidence](Model-evidence.md) pins the actual validated WORK. The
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

This table refines the existing [Session design](../../../04--Design/SDPTool/ProjectGovernance/Session-Execution.md).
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

Review the [generated scenarios and limitations](Model-evidence.md) before
authorizing any implementation. No tool has approved these proposed rules.
