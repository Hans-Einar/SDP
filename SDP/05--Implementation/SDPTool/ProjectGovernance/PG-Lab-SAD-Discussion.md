# Continue the SAD design discussion in pg_lab

Resume the [log-registration pilot](PG-Lab-Design-Pilot.md) at the first owner discussion in T055, under SDP Session 0007, S3/S6 and PLAN-SDP-0018. Continue in Norwegian with me as project owner. Keep repository records in English.

**This turn is for design discussion only.** My preferences below are provisional. Do not start the Master, write implementation code or tests, create a baseline release, or record any design approval. The [earlier continuation prompt](Resume.md) provides background. The pilot's owner gates still apply.

## Recover the existing discussion

Resume `SESSION-PGLAB-0003`, `PLAN-PGLAB-0003` and `KB-PGLAB-003`. Check the current local worktrees and read these records before proposing changes:

- In pg_lab, read `pilot-log-registration/SDP/Discussion.md` and `pilot-log-registration/SDP/Consultation.json`.
- In SDP, read T055 in Session 0007 and `SDP/05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-T055.md`.

The last reported local commits were `2128d0f` in SDP and `5c01d35` in pg_lab. They may be ahead of GitHub. Preserve newer work and the existing PG state. Read this prompt from the documentation branch without switching the pilot worktrees to it. Do not repeat the initial consultation.

Continue with the real SAD. If direct Session-to-SAD dispatch is still unavailable, use the previously documented manual handoff, preserve the actual response and label the handoff accurately. Record the missing dispatch capability as a concrete PG improvement if it is not already tracked. Keep its implementation outside this pilot.

## My provisional answers

| Question | Preference | What I want to discuss |
| --- | --- | --- |
| 1. Identity | **B** — machine ID, production job ID and log number | Can the log number reset within a job? How do we distinguish a delayed retry from a new registration? |
| 2. Changed diameter | **C** — explicit correction with revision history | Defer corrections to a later milestone. Until then, consider returning a conflict and preserving the original when 230 mm becomes 235 mm. |
| 3. Failure tolerance | **B** — survive restart with SQLite | Define when registration becomes durable and when the sender may receive its receipt. |

I favor **alternative B, atomic registration in the repository**. Challenge these preferences where there is a better design. Explain the consequences for concurrent deliveries, lost acknowledgements, corrections and the production summary.

## Architecture for SAD to evaluate

Show a small component diagram and a sequence diagram for a lost acknowledgement followed by a retry. Distinguish input adapters, application services, domain logic, repository interfaces and infrastructure adapters. Show who owns identity, validation, receipt creation, duplicate detection, conflict handling and summary calculation.

Consider interchangeable `MemoryRepository` and `SQLiteRepository` adapters behind the same behavioral contract. Explain how the service can remain independent of SQL, which guarantees both adapters can provide, and which require persistent storage. Discuss deriving the summary from stored registrations so that a repeated delivery cannot increase the count.

## Proposed milestones

| Lab model release | Proposed scope |
| --- | --- |
| 0.1.0 | Baseline registration, validation, repository interface, memory adapter, receipt and production summary |
| 0.2.0 | Atomic duplicate handling, original receipt on identical retry, explicit conflict on changed payload and a persistent SQLite adapter |
| 0.3.0 | Explicit corrections, history and updated production summary |

Assess whether to introduce the atomic repository contract in 0.1.0 or evolve it in 0.2.0. Consider separating duplicate handling from adding SQLite if that would make the Blueprint experiment easier to evaluate. Explain how to test adapter substitution without modifying domain logic. These milestones are proposals. The baseline still needs its own owner decision.

## What I want to learn from the pilot

Use one concrete shortcut, such as an application service writing directly to SQLite, to explain how we would detect an architectural violation even if the functional tests pass. Show which dependencies, endpoints, contracts and protected behavior current SDL and Blueprint can express. Separate automated model checks, code checks, behavioral tests and items requiring review. Identify unknowns explicitly.

For this discussion, label diagrams as conceptual. Once we reach modeling, I want actual SDL-generated viewpoints from validated WORK, with the relevant NOW/TARGET differences, before I am asked to approve the exact design revision. Do not claim a NOW release exists until it does.

**End this turn with SAD's recommendation and at most three unresolved design questions. Wait for my reply.** Do not repeat questions I have already answered. A preference, a question or permission to keep discussing is never approval to implement or release.
