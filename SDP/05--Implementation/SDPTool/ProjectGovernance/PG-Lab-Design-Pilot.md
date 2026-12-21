# Codex pilot — ProjectGovernance with a real owner and a native SAD-to-Master handoff

Continue **Session 0007, S3/S6, PLAN-SDP-0018**, from T054 / PGF3-C1b. Run one bounded pilot in `Hans-Einar/pg_lab`. I am the project owner. Talk to me in Norwegian and maintain repository documents in English.

**The first turn ends with a design discussion.** I want to shape the architecture before I approve it. No implementation, executable scaffolding, new tests, implementation dispatch or model release before the applicable owner decision. Never simulate me, preselect my answer or use an owner credential on my behalf.

## 1. Recover the current state

- SDP branch `sdp/pg-session-design`, last known commit `f60da5464ce4381c5094cabdae1d98e34a5ceeb7`.
- pg_lab branch `test/pgf1-c2c2b-lifecycle`, last known commit `a2872072dfd5567d2e2e9385309ff2f0d7411604`.
- Inspect newer commits, local worktrees, pending operations and active assignments before selecting the actual baseline. Preserve unrelated changes. Follow applicable AGENTS.md, role, Activity, Session and concurrent-work procedures.
- Read the end of Session 0007, the current plan and completion map, `Evidence-PGF3-C1b.md`, `Session-Model-Handoff.md`, PG-A21–26 and the PGF3-C1b operator sequence in `SDPTool/governance/README.md`. Check the available controller, CLI and MCP capabilities against the source you actually run.
- Use a new isolated lab directory and private operational state outside the checkout. Preserve the T054 fixture, its evidence, historical branches and previous stores. Keep the lab assignment distinct from the SDP implementation Session. Follow the repository's identity and record conventions. Select independent review and owner acceptance for the lab step.

Use the real PG controller and native SAD (System Architect / Designer), Master and independent reviewer where supported. Keep roles bounded and sequential. Record actual launch identities, instructions and receipts. If a required integration is missing, report the precise gap and continue the safe design discussion. Label any manual handoff. Never substitute a scripted fixture or ordinary chat for a verified native run.

## 2. Pilot scenario — duplicate log registrations after a connection loss

A forestry machine registers individually measured logs. A connection may fail after the receiver stores a registration but before the sender receives confirmation. The machine then retries. A production summary must not count the same log twice.

Use synthetic data only. Consider a registration containing machine ID, log ID, length in millimetres, diameter in millimetres and assortment. Start the discussion with these examples:

| Case | Example | Decision to make |
| --- | --- | --- |
| First delivery | M1, log 42, 4900 mm, 230 mm, sawlog | What is recorded and returned? |
| Lost acknowledgement | Exact same message arrives again | Which receipt is returned and which side effects are forbidden? |
| Conflicting measurement | M1, log 42, diameter now 235 mm | Reject, request review or support an explicit correction? |
| Another machine | M2 also sends log 42 | What determines identity and how long is it unique? |

Keep the pilot small enough for one Go module and one user-visible change. Use meaningful boundaries between the input adapter, application logic, validation, storage and production summary or event handling. Prefer a local in-memory adapter for a first trial if I agree. State what that implies for restart and concurrency guarantees. No live machine, production data, external infrastructure or Ponsse changes.

Inspect the lab for a suitable existing baseline. Explain what can be reused. If the original Store is too small, propose a minimal baseline and a separate retry-handling delta. Clearly distinguish observed code, proposed architecture and assumptions. Never invent a NOW release. If baseline code or a first model release is necessary, obtain my separate approval for that bounded step and return for TARGET review before implementing the feature.

## 3. First interaction — let me work with the architect

After the short preflight, have the SAD present the following in Norwegian:

1. Explain how the same registration could be counted twice. Show a small Mermaid component diagram and a sequence diagram of a lost acknowledgement followed by a retry.
2. Compare two credible designs under the same criteria. For example, compare a service-side duplicate check with an atomic storage operation that records a log only when its identity is new. Explain ownership, concurrent retries, failure after storage, the effect on the summary and testing cost. Recommend one and identify its limits.
3. Ask at most **three concrete questions** that materially change the design. Start with identity, changed measurements and the required failure guarantees. Offer short alternatives and explain consequences. Let me challenge the proposal and ask the SAD follow-up questions.

**Stop and wait for my reply.** Do not treat a design preference or a request to continue the discussion as approval. Do not start the Master. Preserve a resumable record of the open questions.

## 4. After discussion — prepare the exact design for my review

Reflect my decisions back to me. Iterate with the SAD until the unresolved choices are explicit. Record design impact and Blueprint need separately. This pilot should exercise a required retained Blueprint.

Use ModelGovernance and the supported SDL profile. Model real responsibilities, dependency directions, endpoints, messages, contracts and representative scenarios. Document any behavioral rule that SDL cannot enforce as a named verification obligation. A list of units alone is insufficient.

Checkpoint and validate WORK, generate viewpoints and a retained NOW/TARGET Blueprint from the actual baseline and selected task. Bind the exact scope to the lab Session. Include relevant callers and consumers, allowed changes, read-only context, writable files, protected paths, unresolved mappings and required tests. Explain any missing baseline or unsupported representation honestly.

Run `session-design-context`. Present a concise review page in Norwegian with the actual NOW/TARGET differences, diagrams, contract changes, invariants, file scope, acceptance cases, remaining risks and the exact `reviewRevision`. Link the evidence. Show how each important design choice affects implementation.

**Stop for my explicit design decision.** Offer approval, changes requested or rejection. Provide a ready-to-use trusted owner procedure for the exact inspected revision using the installed CLI. Keep the full revision visible. I perform the owner-only action myself. Do not ask me to construct JSON manually. If the trusted path is unavailable, report the blocker. Never use agent MCP or an agent shell to impersonate the owner.

For changes, update WORK and regenerate the affected artifacts. Present the new revision for review. For rejection, stop the affected assignment. For approval, verify the committed `session-design-decision` and resume receipt against the current basis. Any drift invalidates dependent authorization.

## 5. Only after a verified approval — run the implementation

- Start the native Master through PG with the exact committed assessment operation, approved design revision and unchanged task intent. Give it the actual compact brief, retained decision and Blueprint references. Preserve the original read/write boundaries.
- Before its first edit, require the Master to explain the changed path, protected contracts, forbidden shortcuts, remaining unknowns and verification obligations from the handoff. Compare this explanation with the approved design. Record any missing context or manual coaching. Stop for clarification on material mismatches.
- Implement only the accepted delta. For example, prevent an input adapter from bypassing the application boundary or a summary from being updated twice on a retry. Do not let the implementation silently expand scope or weaken tests.
- Run real Go tests for first registration, identical retry, conflicting payload, a second machine and the agreed failure cases. Include simultaneous duplicates if concurrency was selected. Demonstrate a failing regression test against the old behavior where feasible, followed by a passing run on the candidate. Retain actual logs and candidate identities.
- Use an independent reviewer in a fresh read-only context. Check the implementation against the agreed architecture as well as test results. Ask whether a plausible shortcut could pass the tests while violating the design. Route failures through PG rework. Preserve evidence and return to me for changes to the design basis.

## 6. Acceptance, release and pilot report

Present the exact verified code and model CANDIDATE, review findings and remaining limitations. Wait for my separate result acceptance. Obtain explicit authorization before any lab model RELEASE. Follow the documented `session-model-context`, owner and disposition procedure, including exact candidate, predecessor, code digest and checks. Keep test model release separate from product publication. Never merge or publish a product release.

Report what was native, manual, simulated, blocked or untested. Include the branch and commit references, test evidence, review revisions, actual owner decisions and the next resumable action. Evaluate whether the Blueprint gave the Master enough context, which dependencies it missed and which architectural rules were machine-checked versus reviewed manually.

Keep this pilot focused. Leave issue #61, KB050, KB059, Ponsse, PG Hub, new opcodes and any new execution engine untouched. Record product gaps separately. Do not declare all of PGF3 or Session 0007 complete from this trial.
