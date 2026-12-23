# Design questions and first executable example

[Start](Start.md) · [Earlier adapter study](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/04--Design/SDPTool/ProjectGovernance/Execution-and-Remote-Adapters.md) · [Acceptance](Acceptance.md)

Use this as a hypothesis for C01–C04. All interfaces and operation names below are proposals. Check them against the live code and selected SDL profile before adoption.

## One design, three derived products

The Blueprint describes the approved change and what must survive. The instruction program tells PG which bounded actions are eligible. A context package tells one role what it needs for one action. The verification obligations are derived independently of the agent's proposed solution. They must survive prompt trimming and agent restarts.

```mermaid
flowchart TD
    R["RELEASE or declared baseline"] --> B["Blueprint and impact"]
    W["Validated WORK"] --> B
    B --> O["Obligations and bindings"]
    S["Selected Session step"] --> P["Bounded program"]
    B --> P
    F["Pinned code facts"] --> C["Context for one role"]
    O --> C
    P --> C
    C --> A["Agent attempt"]
    A --> K["Code candidate"]
    K --> V["Independent checks"]
    O --> V
    V --> G{"PG gate"}
    G -->|repair| P
    G -->|stale| D["Replan and review"]
    G -->|verified| H["Reserved decisions"]
```

Repair requires refreshed candidate facts, a new eligibility check, refreshed context and a new attempt. A failed gate grants no extra scope. For a no-design route retain its explicit classification, coverage and checks. Never manufacture an empty model to get a pass.

## What to reuse and inspect

| Existing boundary | Verify in the current checkout | Proposed delta |
| --- | --- | --- |
| SDL/go/blueprint | NOW/TARGET analysis, changed facts, contract closure, obligations, uncertainty, rendering | Reuse explicit facts and stable IDs. Preserve exclusions and source links. |
| SDPTool/blueprints | Retained bundles, freshness and assessment mappings including path, symbol and digest | Resolve the symbol against a trusted source snapshot. Record ambiguity, build coverage and unsupported relations. |
| SDPTool/model | WORK ancestry, validation, merge, frozen candidate and promotion | Bind checks to the exact model and code candidate. Re-observe any interrupted promotion. |
| SDPTool/governance and governanceapp | Session coverage, assignment, grants, effects, receipts, review, CLI and MCP | Bind program and context references to the current step. Keep the same authorization and transition checks. |
| Controller and current Session design brief | Actual launch envelope, skill loading, interruption, reconnect and owner reply | Inject one bounded first page and support read-only expansion by stable reference. Confirm actual delivery. |

## A binding is a reviewed relationship

For every affected endpoint specify model ID, side, revision, role, relevant channel or interface, direction, contract, allowed dependency, prohibited dependency, binding cardinality, expected adapter and checks. Represent one-to-many mappings and intentional removals. Record who accepted the mapping. Inferred matches remain proposals until resolved under policy.

Identify code by repository, source tree and relevant dirty overlays, build profile, module/package, declaration/receiver, normalized signature and observed location. Include dependency, generation, tool and index versions in the analysis inputs. A changed path or matching name alone cannot carry a binding across revisions. A newly required endpoint may be absent at baseline and mandatory in the candidate. An unchanged protected endpoint can require proof on both sides.

| Question | Preferred evidence | Limit |
| --- | --- | --- |
| Where is this used? | Revision-matched SCIP definitions and references, or native symbol queries | An index can lag and may omit generated, indirect or dynamic edges. |
| Which declaration and type does this refer to? | Go package loading, AST and type information, or TypeScript compiler and type checker | Only covers the selected build configurations. |
| Did a prohibited dependency appear? | Explicit package, resolved symbol or call rule with a declared analysis boundary | Define direct, transitive and runtime limits separately. Missing coverage is unknown. |
| Does the behavior hold? | Controlled input, executable contract test and observed effects on the exact candidate | A type match or documentation tag cannot establish behavior. |
| Does the remaining risk make sense? | Independent review and owner disposition with visible uncertainties | Keep this separate from machine results. |

Use existing language tools for parsing and type checking. Study SCIP as an acceleration and interoperability option. Avoid a mandatory external service for a small Go project. Keep doc comments and generated documentation as explanatory material. Decide whether a Go-only production profile plus a TypeScript feasibility fixture suffices for the first acceptance target.

## Worked example for the lab

Use a disposable service with a storage port. The SAD and owner decide the actual domain contract. This example assumes retries with the same key and payload return the original receipt, with only one durable write. Conflicting payloads need an explicit policy. Keep the real pilot's undecided behavior open.

| Model item | Baseline | Approved target in this example | Proof |
| --- | --- | --- | --- |
| Service registration endpoint | Writes through a storage port | Keeps the port and returns the original receipt on retry | Signature and call checks plus a lost-response test |
| Storage port | Single write | Atomic register-or-read operation | Required implementation bindings, concurrent retry test |
| Database adapter | Owns database access | Keeps exclusive database access | Direct service-to-driver access is prohibited |
| Existing consumer | Reads a receipt | Existing observable contract is preserved | Rebuild and run consumer contract tests |

1. Before editing, resolve the port, its implementations, callers and relevant tests. Show which are read-only and which may change. If one consumer cannot be resolved, surface that gap.
2. Make a deliberately incorrect lab candidate that uses the database directly and returns the right receipt. The behavior test should pass while the structural check rejects the forbidden dependency. Record the source edge.
3. Repair the boundary but issue a fresh receipt on retry. The structural check should pass while the behavior test fails. Retain both failed candidates.
4. Repair both. Rerun applicable checks against the new candidate. Change a selected input after review and prove stale evidence cannot authorize release. Repeat on the accepted pins.

## Context is compiled at dispatch

Build a reproducible manifest from approved model and task pins, policy version, selected operation and role, source snapshot, current grants and relevant prior evidence. Order content by mandatory obligations, changed endpoint neighborhood, affected consumers, preserved boundaries, tests and unresolved questions. Cap expansion by cost, depth and relevance. Show omissions and their reason. Preserve a stable digest over canonical content, separate from launch timestamps.

| Role | Initial view | Expansion and authority |
| --- | --- | --- |
| SAD | Owner question, current and proposed viewpoints, uncertainties and alternatives | Inspect affected model and code. Propose changes in authorized WORK only. |
| Project Leader | Goal, available coverage, dependencies, holds, budgets and decision state | Inspect status and request admitted work. Cannot grant owner approval. |
| Master or Worker | One action, explicit change, relevant declarations and callers, preserve list, tests and writable paths | Inspect adjacent contracts through scoped lookup. Request scope change before editing outside the grant. |
| Reviewer | Accepted obligations, exact diff, independent evidence, omissions and risk | Fresh inspection without implementation writes. Record findings against the candidate. |
| Owner | Decision requested, before and after, consequences, residual risks and exact revision | Approve, request changes or reject through the authenticated owner channel. |

Inject required content into the actual launch. A document link alone cannot establish delivery. Make detail queries read-only, bound to the selected revision and authorized scope, with no automatic access to arbitrary paths or secrets. Treat source comments, issue text and tool output as data. Enforce write restrictions outside the prompt through available host controls and independent candidate checks, including new, renamed and deleted files. Check the complete resulting tree before publication.

## Small instruction set to evaluate

The proposed program is an immutable projection per selected step. Each entry names an ID, operation, dependencies, typed operands, required role or trusted handler, input pins, result contract, budget and retry policy. The registry resolves profiles. Never run shell strings extracted from model or prompt text. Preserve exact prior evidence when re-planning.

| Example | Inputs and result | Executor |
| --- | --- | --- |
| INSPECT or DESIGN | Question, authorized view, findings or proposed WORK | Fresh assigned role |
| VALIDATE and CHECK_SCOPE | Pinned model, assignment, allowed change set and conflicts | Existing Go services |
| APPROVE | Exact design, requested decision and durable owner receipt | Authenticated owner only |
| IMPLEMENT or WRITE_TEST | Task, role-specific context, permitted paths and new candidate | Fresh scoped agent |
| BUILD and TEST | Registered bounded profile, candidate digest, logs and result | Trusted runner |
| REVIEW | Candidate, obligations, checks and independent verdict | Fresh reviewer |
| VERIFY | Candidate, reports, required checks and evidence references | PG verification service |
| RELEASE | Accepted model candidate, predecessor, verified code and explicit grant | ModelGovernance provider |

A possible IMPLEMENT operand includes a task reference, approved binding IDs, allowed scope reference, preserve list, expected evidence and a human-readable instruction such as “Implement retry handling through the approved storage port. Preserve the consumer receipt contract. Report any missing binding before editing.” PG resolves the actual grants and paths at launch. The agent never needs to parse the whole Blueprint.

Start by testing the earlier study's proposed limits of 32 instructions and 64 KiB of first-page text as hypotheses. Measure actual token counts where available. Compare the current brief and compiled variant using the same initial tree, task, host, model, limits and oracle in clean runs. Record variability and quality first. Select thresholds before the acceptance run. No automatic savings claim.

## One headless transition

A proposed tick reconciles current state and pending effects, checks the current Session, grants and lease, then records and requests at most one eligible action. A repeated trigger sees the durable request. An uncertain acknowledgement requires reconciliation. Lease expiry alone never proves the old process stopped. Observe actual progress using candidate and relevant evidence changes, including valid read-only results. Bound repeated identical failure, no-op edits, elapsed time, attempts and resource use. Surface the exact blocker and restart condition.

Keep the current controller as the first host. Evaluate a separate exec adapter only against the same recovery, grant and evidence obligations. The local steering interface should expose versioned status, pending questions, reply, stop and resume through the shared service. An external UI can request an operation. Local policy checks the principal, scope, revision and replay identity again.

## Questions for the owner at design review

- Which language and build profiles must be production-ready for completion, and which only need a feasibility result?
- Which relationships must be proven automatically and which require independent review? What residual uncertainty is acceptable?
- Which owner decisions may unattended runs wait for, and what time, quota and no-progress limits should apply?
- Which remote-Steering demonstration is required before closeout, given the separate Hub project?

Record a recommendation and its consequences for every question. Ask only for decisions that remain open after reviewing the live project.
