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
