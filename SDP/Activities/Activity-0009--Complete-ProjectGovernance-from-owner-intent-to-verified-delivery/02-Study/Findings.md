# C01 findings · What a new agent can safely infer

**Use compiler results for required Go bindings. Use an index to find likely
sites quickly.** In the example both controller calls were visible in SCIP.
Following the interface's implementation relationships alone would have shown
the agent two test doubles and hidden the production adapter.

[Input inventory](Baseline.md) · [Role examples](Examples.md) · [Original checks](../06-Verification/Acceptance.md)

## M1 · Evidence paths

| Boundary | No design change | Design change |
| --- | --- | --- |
| Intake | [T048](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF7-C1a.md) used a bound lab assignment and explicit no-design assessment. | [T054](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1b.md) used a synthetic baseline, two WORK branches, merged facts and a retained Blueprint. |
| Discussion | Native Master stopped for a question. A fixture reply arrived through the terminal and a fresh attempt continued. | Fixture roles supplied approval. In the [later separate trial](../../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-T055.md), a native leader and SAD communicated through manual relay. |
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
[LeaderHost.CoordinatorTools](../../../../SDPTool/governancecontroller/leader.go#L21).
Production calls appear in [leader](../../../../SDPTool/governancecontroller/leader.go#L212)
and [review](../../../../SDPTool/governancecontroller/review.go#L118).
[Open](../../../../SDPTool/governancehost/client.go#L82) returns the actual
[Client](../../../../SDPTool/governancehost/client.go#L363) supplied to both
[leader](../../../../SDPTool/cmd/sdp-controller/leader.go#L122) and
[review](../../../../SDPTool/cmd/sdp-controller/review.go#L94) constructors.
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
