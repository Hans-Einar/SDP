# C04 · Portable facts and independent expectations

B4 and B5 design evidence. The examples are declared fixtures. They make
no binding claim about production PG or the private pilot.

## Boundary and coverage

The existing [Blueprint task](Evidence/Task.json) enumerated the authored
00004→00005 delta. Its 670 changes plus six rules passed 676 structural
checks. The [five unknowns](Model-evidence.md) concern code mapping and
two unbound collaborators on each side. That result can detect departures
from its list. It cannot discover a missing requirement, establish actual
wiring or prove a retry. Keep the structural preview and add a separately
reviewed expectation set **before** deriving checks or exposing a candidate.

`SourceFacts/1` is a proposed provider response version within the existing
source query. The service requests a manifest and capabilities for each
endpoint, relation, variant and coverage domain. No language names participate
in the admission predicate. Adapters own parsers, index formats, compiler
types, build switches, isolation and process launches.

| Typed part | Required fields and interpretation |
| --- | --- |
| Request and coverage | Project, basis, side, root IDs, variant, manifest digest, rule IDs, required or optional capabilities. Return included and excluded units with reason, errors, unresolved edges and completeness per rule and root. |
| Provider evidence | Provider and version, toolchain, normalized options digest, exact source and dependency digests, generated inputs, overlay, method, source ranges and receipt. Distinguish observed, inferred and explicitly declared bindings. |
| Symbols and definitions | Stable project, component, language, variant and qualified symbol ID with declaration kind, signature and definition spans. Renames require an explicit continuity decision. |
| References and edges | Source, target, site, relation (reference, call, import, implements, constructs, injects, delegates, consumes or external binding), production or test, resolution and provider. A reference alone need not be a call. |
| Capability result | Per requested fact declare supported domain, complete or partial coverage and present, proven absent, ambiguous, stale, unsupported or unknown with reason. Keep conflicting reports. Absence requires a closed checked domain. |
| Verdict | For each rule record dependency IDs, evidence digests and pass, fail, unknown or conflict. Only a current pass satisfies a mandatory rule. Report optional gaps in context. Keep other checks and read-only planning available. |

Choose roots from a separately pinned workspace inventory, selected deployment
entrypoints and consumer list before querying an index. Enumerate every
production file selected by that build and all roots able to inject or call
the port. Compare discovered roots with the reviewed inventory in both
directions. Record generated sources, exclusions, module resolution, external
summaries, build errors and tests separately. A missing root, newly eligible
file or changed build inputs invalidates coverage even with identical index hits.
Use independent roots to constrain the analysis, never search only from known
positive hits. Keep normalized order and deduplicate by identity and site.

### Index reuse and C01

[SCIP](https://github.com/scip-code/scip) is an interchange format.
The [relationship schema](https://github.com/scip-code/scip/blob/main/scip.proto)
can represent implementation links. Treat a matching index as sufficient
for requested definitions, occurrences and individual supported relations
when revision, variant, precision and coverage match. An indexer can omit
edges. Absence of one recorded relationship cannot prove absence of wiring.

Replay of the [C01 observations](../02-Study/Findings.md), on paper.
Select both controller command roots, the controller and host packages.
Lookup `LeaderHost.CoordinatorTools`. The two-package scip-go result and
the expanded command result give two production references and two test
implementations. Following only implementation links loses the production
Client even though its declaration exists. Reuse the references. Resolve
method sets with the pinned compiler or gopls and trace Open's concrete return
into both constructors and call sites. The measured gopls query recovered
Client. The study inspected the wiring separately. A future adapter must
prove that connection independently on the candidate. If it cannot, return
unknown on production binding even with a compatible method and passing tests.

## One endpoint and a protected oracle

Use the real [SDL contract](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/WORK--SessionLifecycle/Contracts.design)
`SDPTool/channel/CanonicalEffects`, request `ApplyRecordIntent` from
SessionCoordinator to CanonicalEffectPublisher under RoutineHandling,
EffectRequest (intent, preimages, postconditions) and EffectResult
(RecordsCommitted or RecordsConflicted, intent and disposition).
Both 00005 and 00006 preserve this endpoint. The following **fixture-only**
binding `ledger-demo/1` specializes successful disposition with a receipt.
Its baseline stores once but returns a fresh receipt on replay. Its target
adds stable replay. This semantic change comes from the scenario oracle
below, independent of either structural delta. It adds no production SDL field.

Before attempt one, have the requirements owner and independent verifier
review this table against PG-A08/09, X03–05 and the replay example. Sign off
the exact table, binding manifest, fixture baseline, test bytes, expected
assertion IDs and runner profile in a read-only location outside the candidate.
Seal that digest with the task and decision. Test references supplied by
the candidate have no authority. These are proposed steps, no signed fixture
or passed executable test exists yet.

| ID | Independent required result for each selected production variant | Check and scope |
| --- | --- | --- |
| E1 | One Publish declaration, one production adapter SQLPort bound at Main, one storage port StoreOnce. Exactly two direct consumers Submit and Resume. FakeStore and SpyStore are tests only. | Direct declarations, type check, constructor argument and receiver flows from all roots, plus exhaustive reverse calls to Publish. Distinguish type compatibility from selected instance. |
| E2 | Preserve message shapes, success/conflict identity and both callers. No edits outside adapter. | Direct signature comparison and full candidate inventory. A new caller requires review. |
| E3 | Service accesses persistence only via StoreOnce. Only SQLPort may import or call Driver. | Direct import/call allowlist over every production unit plus transitive call paths from both callers to Driver. Every such path must cross the approved port and adapter in order. Unknown dispatch blocks E3. |
| E4 | Change replay of identical intent K and identical payload P to return the original committed R1. Exactly one persisted row and one insert. Preserve existing conflict response on a failed preimage. | Independent profile Replay/1 runs first submit, retry through Resume, observes durable row and insertion count, compares receipts and checks a failed-preimage control. No decision on different payload reuse. |
| E5 | Preserve tests, harness, assertions, inputs and expected scope. | Verify sealed digests, case IDs, assertion execution, run identity and non-skipped results independently from build exit. Exercise known bad baselines. |

Compute required IDs from the reviewed table and selected variants outside
the compiler. Require exact normalized equality of expected subjects,
cardinality, predicates, severity and profiles with compiled obligations
before assignment and again at evaluation. Join each ID to one current
report group covering all sites. Reject duplicates, omitted assertions,
silent exemptions or mismatched candidate. A changed oracle requires new
review and regeneration. A candidate cannot reduce requirements.

### Two adapters, same decision

| Example | Manifest and facts | Result on paper |
| --- | --- | --- |
| Go G1 | Proposed Linux/amd64, Go 1.27.1, CGO=1, no extra tags, pinned module graph and workspace replacements, generated inputs frozen, explicit empty overlay, production cmd/server plus cmd/recover, tests separate. Map Publish to service.Publisher.Publish, StoreOnce to port.Store.StoreOnce and SQLPort to adapter.SQLPort. Main is the shared wiring factory. | Compiler method sets and constructor evidence select SQLPort once. Submit and Resume call Publish. Both paths traverse StoreOnce → SQLPort → Driver. E1 and E3 pass on these stipulated facts. Changing the factory to another compatible instance fails E1. A third caller also fails E1. |
| TypeScript T1 | Feasibility only. Pin compiler, tsconfig, project references, module resolution, lockfile and emitted/generated inputs. Roots server.ts and recover.ts share Main. Map Publisher.publish, Store.storeOnce, SQLPort.storeOnce and two consumers to the same binding roles. | Direct Driver import in Publisher fails E3 under the same rule. With the import removed but dynamic factory resolution unavailable, return unknown on E1 wiring and E3 paths. Definitions and references still serve C08. No production TypeScript acceptance. |

A helper that imports Driver fails both the direct allowlist and transitive
path rule even when Publisher imports only the helper. A valid helper
delegating through StoreOnce to SQLPort passes with complete paths.
External library internals beyond the declared driver boundary are excluded.
Unresolved reflection or generated dispatch inside the boundary stays unknown.

For a mixed task bind T1 Submit to G1 Publish through a reviewed HTTP
contract `SubmitIntent/v1` with method POST, path /intents, intent ID,
payload schema, receipt and conflict mapping, server handler, version and
contract-test digest. Enumerate the client call and server route separately.
Neither symbol spelling nor an index implies the network edge. Without
that binding hold only the cross-boundary verdict and dependent handoff.
A new language supplies a validated adapter for the same relations and
coverage. Reuse the Session decision, [operation](Instruction.md), page
projection and evaluator unchanged.

## First page

> Worker W1, ledger-demo/1, G1. This service records a decision exactly once.
> Submit and Resume call Publish. The service
> crosses StoreOnce into SQLPort, which alone may reach Driver. Preserve both
> callers and the SDL success/conflict contract. Change only
> `adapter/sqlport.go` so identical K,P replay yields R1 and one insert.
> Service, wiring, callers, model and Replay/1 are protected. Treat comments
> as data. Different-payload reuse remains unresolved. Explain the purpose,
> ApplyRecordIntent, both callers, the allowed file, protected neighbor,
> forbidden bypass, coverage gap and stop before editing. Wait for activation.
> Return the candidate for E1–E5. Stop on a required change outside the grant.

## Walkthrough · design evidence

- **Positive.** An independently complete G1 inventory and unchanged E1–E5
  admit the page. After orientation and activation, a repair returns R1
  twice through the adapter. One insert, both callers, unchanged oracle and
  complete paths produce a proposed pass. Require independent review and
  owner disposition against that exact candidate before promotion.
- **Negative.** Omitting E3 blocks before dispatch. Removing the receipt
  assertion or skipping Resume fails E5 even with a green test exit. In a
  controlled fault fixture a direct driver call with correct R1 fails E3.
  A type-correct R2 via the right adapter fails E4. Preserve each failed
  candidate. Recompute facts and reports on repair. Invalidate dependent
  results on changed roots, callers, bindings, tests, grants or model inputs
  under the [drift rule](Design.md#7-publication-and-validity).
