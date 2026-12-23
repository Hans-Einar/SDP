# KanBan reconciliation packet

[Start](Start.md) · [Session plans](Sessions.md) · [Coverage](Acceptance.md)

These are reviewable planning inputs for the current SDP checkout. No board identity or event number is reserved here. The authoritative cards, worklogs and ledger remain in the product checkout.

## Proposed new card bodies

| Subject | Proposed primary need | Contributions | Added cases |
| --- | --- | --- | --- |
| [FACTS](Cards/FACTS.md) | Revision-bound code facts for model endpoints | C01–C04, C06 | X02, X03 |
| [CHECKS](Cards/CHECKS.md) | Check approved SDL obligations against a code candidate | C02–C04, C07, C12 | X04, X05, X10 |
| [CONTEXT](Cards/CONTEXT.md) | Compile and inject bounded assignment context | C01–C04, C08 | X06, X07 |
| [PROGRAM](Cards/PROGRAM.md) | Compile a bounded Blueprint program for one Session step | C03, C04, C09 | X08, X10 |
| [TICK](Cards/TICK.md) | Resume one eligible PG action safely on a headless host | C03, C04, C09–C11 | X09, X11, X12 |

For each subject, search all directories, worktrees, aliases, ledger history and related Sessions by need and acceptance criteria. Prefer an existing card if it owns the same outcome. Add the missing criteria there and record the match. Create a new primary only for a distinct gap. A second run must find the first result and produce no duplicate or empty events.

## Proposed additions to existing records

Use the following paragraphs as worklog or contribution text where they add information. Resolve subject labels to actual links. Compare the baseline with the current file by stable ID. Keep existing history and subsequent decisions. Do not copy an obsolete state or append a future delivery as fact. Use only a cross-reference for another project's card.

### [KB-SDP-004](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23004--Proposal--Design-traceability.md) · backlog at T054

Carry one trace from an approved SDL identity through versioned bindings, current code facts, a changed candidate and the evidence that accepts or rejects it. FACTS supplies observed declarations and CHECKS evaluates required relationships. Preserve the broader policy and unrelated project decisions. Contribute to C06–C07.

### [KB-SDP-036](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23036--Proposal--Request-routines-and-process-control.md) · backlog at T054

Exercise a covered request, ambiguous goal, missing coverage and a genuinely new goal. Verify that leader intake selects the right routine, reuses existing records and creates separate work only for a demonstrated gap. Link C02 and C10 to PG-A01–03 and PG-A19.

### [KB-SDP-037](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23037--Proposal--Observable-routine-state-machine.md) · backlog at T054

Project step, host, effect, owner wait, coverage and uncertainty independently. Require visible reasons for an idle or blocked headless run and explicit treatment of time gaps. Link C09–C11 to PG-A14, PG-A18, PG-A29 and PG-A30. Preserve the wider routine scope.

### [KB-SDP-038](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) · in-progress at T054

Carry forward the current app-server controller and common Go service. Reconcile native host compatibility, direct role dispatch, trusted context delivery, bounded headless progression and interrupted-host recovery against real evidence. C05 and C08–C12 contribute to PGF2 and PGF4–PGF7. Preserve each prior bounded delivery.

### [KB-SDP-042](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23042--Proposal--Goal-oriented-sessions-and-roadmaps.md) · backlog at T054

Use the new Activity to connect scoped Session contributions to actual plan milestones and predecessors. Demonstrate adoption, change and successor transfer without duplicating a Session or closing an unrelated card. C00 and C10 contribute to PG-A02, PG-A28 and PG-A29.

### [KB-SDP-043](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23043--Proposal--Event-derived-session-timelines.md) · backlog at T054

Keep observed timestamps and gaps available for a later timeline. PG-A14 checks provenance only. Timeline rendering remains outside this Activity.

### [KB-SDP-050](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/active/%23050--Proposal--Semantic-blueprints.md) · gate-review at T054

Retain the outstanding SDL-only review and existing owner conditions. Use the approved structural projection as a baseline for C01 and C04. Record which existing coverage and exclusions survive a revision change. Additional code-derived context belongs to a distinct planning decision. No pilot acceptance inferred.

### [KB-SDP-052](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) · in-progress at T054

Reconcile T054 and later pilot evidence. Identify direct versus relayed SAD conversation, native Master dispatch, real owner decisions, design drift and model disposition. Complete admission, supervision, replan, failure recovery, integrated verification and actual owner trial through C05 and C09–C13 under PGF1–PGF9. Keep the local attention and reply path here.

### [KB-SDP-054](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · backlog at T054

Retain the external service and frontend handoff. C03 defines the local authenticated steering boundary. C12–C13 must demonstrate the selected remote-Steering obligation or secure an explicit owner disposition. No external deployment, repository or new remote authority is selected.

### [KB-SDP-058](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md) · backlog at T054

Propose a paired comparison of the existing brief and compiled context. Use matched tasks, sources, host settings and budgets. Report missed constraints, verified results, exploratory reads, observed tokens, retries and elapsed time separately. C01 and C08 use available evidence. New instrumentation and thresholds require selection.

### [KB-SDP-059](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) · onHold at T054

The owner has requested planning of the SDL plus code-derived context slice. Study it in C01 and isolate the proposed CONTEXT contribution. Record the existing SDL-only experience and obtain a scoped decision before implementation. Preserve the original hold for runtime snapshots, traces and simulation. Do not reactivate the whole proposal.

### [KB-SDL-006](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/KanBan/backlog/%23006--SDL--Study--Executable-channel-tests-and-unit-bindings.md) · backlog at T054

Cross-reference only. C07 should identify one compatible channel or Unit binding where the existing profile supports it. Document unsupported semantics explicitly. Leave the SDL board, plan scope and activation unchanged.

## Registration and consistency checks

1. Resolve the real owner source and current board identity. Create a table of subject, existing or new ID, contribution, plan, canonical location, evidence and remaining acceptance. Preserve closed capabilities such as ModelGovernance and host compatibility as dependencies. Inspect later live records for additional scope.
2. For each genuinely new card use the live template and next free number across every directory and ledger. Replace all placeholder fields with actual values. Keep one metadata table, one CardState, a real timestamp and traceable source. New proposals begin in backlog. Add the Activity link after creation using the live update procedure. Avoid circular prerequisites.
3. Register changed cards, worklog, index, references and matching append-only management events consistently. Preserve other writers, original event bytes, historical timestamps and current holds. Check for collisions immediately before commit. No planning-only Traceability events. Never mutate a cross-project board just to create a backlink.
4. Re-read projections and run the project's current board, ledger, link, plan and Activity validation. Verify unique IDs, existing paths, no unresolved template fields, no orphan references, no accidental state changes and no duplicate obligations. If a scope conflict remains, leave that contribution pending and continue independent work.
5. Return actual created/updated/unchanged records, reasons, new event references, outstanding decisions and validation output. Record where each planning label was resolved. Do not leave these drafts as a second board.
