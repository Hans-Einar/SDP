# Resume ProjectGovernance in Hans-Einar/SDP

Continue Session 0007, steps S3 and S6, under **PLAN-SDP-0018**. The goal is a practically usable, autonomous development workflow that respects architecture, owner decisions and verified model releases. Resume the existing implementation. Preserve its architecture and plan.

[Issue #61](https://github.com/Hans-Einar/SDP/issues/61) is temporarily deferred. Use it as design input only. Its planning-only scope does not replace the existing ProjectGovernance implementation mandate. Leave the issue unchanged.

**First report the recovered state briefly, then continue implementation in the same run.** Sections 3, 4 and 6 identify design questions to address alongside the local workflow. They do not require a new engine, a deployed service or a web client before completing PGF3.

## 1. Recover the existing work

Read the repository's [AGENTS.md](../../../../AGENTS.md), applicable directory instructions and relevant SDP skills. Start with the [SDP entrypoint](../../../../Skills/sdp/SKILL.md). Recover these records in the current checkout:

- [Session 0007](../../../Sessions/session-%230007--Project_governance.md), especially the roadmap, T039, T041 and the end of T053. Check for later turns before selecting work.
- [PLAN-SDP-0018](Plan.md), the [completion map updated through T053](Completion-status-T048.md), [PGF2-C1c evidence](Evidence-PGF2-C1c.md) and [PGF3-C1a evidence](Evidence-PGF3-C1a.md).
- [Design](../../../04--Design/SDPTool/ProjectGovernance/Design.md), [Session execution](../../../04--Design/SDPTool/ProjectGovernance/Session-Execution.md), [Session model handoff](../../../04--Design/SDPTool/ProjectGovernance/Session-Model-Handoff.md) and [acceptance cases](../../../04--Design/SDPTool/ProjectGovernance/Acceptance.md).
- [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) and [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md). Resolve moved cards by identity.

The last known checkpoint is [PGF3-C1a, 3 November 2026](https://github.com/Hans-Einar/SDP/commit/34ee535fbf6257b73d2fa0c7fbe4f9d5131aaf5e). Verify it against current Git history, local worktrees and any newer work. Preserve subsequent SDPTool architecture migration, Activity management and shared runtime distribution changes. The historical `sdp/project-governance-pilot` branch is obsolete as a development baseline. The branch carrying this prompt is for documentation. Select the correct working branch under the plan's Git policy.

Follow [concurrent-work preflight](../../../ProjectManagement/Concurrent-Work-Preflight.md) and [Activity compatibility rules](../../../Activities/README.md). Reuse the existing Session and plan. Preserve other work and identify any overlapping writers before editing.

## 2. Continue the existing implementation

At T053, PGF2-C1c had demonstrated one native leader-to-worker handoff. PGF3-C1a could inspect a Session's exact SDL design basis, including validated WORK and any required Blueprint. Inspection alone granted neither design approval nor dispatch. Verify this in `SDPTool/governance/session_design.go` and the start and recovery guards in `session_work.go`.

**First implementation boundary, if still open:** record the actual owner's design decision against the inspected Session review revision. Reuse existing decision and provider logic where applicable. Keep the Session responsible for the selected work. Do not attach an independently activated assignment after the fact.

1. Bind the decision to the exact Session, step, assessment, WORK identity and digest, task, writable and protected scope, and required Blueprint revision and event. Preserve approval, requested changes and rejection as distinct outcomes. Prevent agent impersonation of the owner.
2. Admit design-changing work only on a current, approved basis. Recheck at start and continuation. Hold affected work on drift, conflict or uncertain recovery. Preserve unaffected work and support explicit replan and review.
3. Integrate compatible WORK models using ModelGovernance history and common ancestry. Retain validated checkpoints and regenerate affected viewpoints from checked SDL. Never edit model metadata or checkpoint history by hand.
4. Verify the implementation, freeze the exact CANDIDATE and require the applicable acceptance and RELEASE with code evidence before full closeout. Preserve actual owner and release authorization requirements.

Assess design impact and Blueprint need separately. Every design change requires SDL WORK. Preserve the existing explicit no-design route. Keep structural validity, design approval, implementation verification and model release distinct. Never bypass guards to make a test pass.

Exercise stale inputs, unauthorized callers, duplicate requests, recovery and the unchanged no-design path. Follow PG-A21–23 and the integrated PG-A25 journey in `pg_lab`. Continue remaining PGF1–PGF9 obligations according to dependencies and existing acceptance criteria.

## 3. Assess executable Blueprints

Investigate a bounded, machine-readable execution program derived from an existing Blueprint. Record a concise assessment of reuse, gaps and future extension points.

Read the existing implementations in `SDL/go/blueprint/`, `SDPTool/blueprints/`, `SDPTool/blueprintstate/`, `SDPTool/governance/`, `SDPTool/governanceapp/` and `SDPTool/model/`. Review the [Blueprint owner-intent assessment](../../../04--Design/SDPTool/Blueprints/Owner-Intent-Assessment.md), [Session 0008 T016–T018](../../../Sessions/session-%230008--Semantic_blueprints.md), KB059 and [SDL action-core 0.1](../../../../SDL/docs/profiles/SDL-Executable-Action-Profile.md).

Consider a small versioned instruction set with typed operands. Evaluate these candidates against existing operations:

| Executor | Candidate operations |
| --- | --- |
| Fresh, bounded Codex context | `INSPECT`, `DESIGN`, `IMPLEMENT`, `WRITE_TEST`, `REVIEW` |
| Trusted Go handlers | `VALIDATE`, `CHECK_SCOPE`, `BUILD`, `TEST`, `VERIFY`, authorized `RELEASE` |
| Actual owner | `APPROVE` |

For each instruction, consider combining shared project and Blueprint instructions, its prompt and typed operands, exact NOW and TARGET revisions, generated SDL viewpoints, dependencies, endpoints, contracts, writable and protected paths, invariants, verification obligations and structured results from prior steps. Give the agent broader read context than write scope. Keep permissions and transition rules enforceable independently of prompt text.

Determine how current Session execution bindings, typed operations, persistent state and receipts could support this without a competing workflow engine. Keep KB050 and KB059 at their current disposition unless explicitly selected by the owner. This continuation excludes a general-purpose VM, new SDL grammar, runtime-state capture and automatic source-code analysis.

## 4. Preserve practical autonomy

Keep unattended Linux execution in view. Assess existing controllers, host requests and MCP for fresh agent contexts, automatic continuation, bounded retries, progress detection, durable recovery and human escalation. Evaluate `gh sdp tick` and `codex exec` as optional host adapters. Preserve the working app-server implementation and evaluate reuse before introducing another execution path.

## 5. Execution and reporting policy

Begin with a short recovery report covering completed work and evidence, remaining obligations, changes since T053, the exact next implementation milestone and material architecture conflicts. Then proceed without waiting for routine confirmation.

Prioritize one complete, usable workflow from reviewed design through verified code and accepted model release. Use focused checks for changed behavior. Consolidate independent review and broad regression at a meaningful integration boundary. Maintain the existing Session, plan, KanBan, SDL models, ModelGovernance history, evidence and traceability in English. Keep milestone commits scoped and distinguish delivered work from pending obligations.

Stop affected work for genuine blockers, unresolved architectural conflicts or a required owner decision. Continue independent authorized work where possible. Never fabricate approval, acceptance, verification or model release. Do not merge or publish releases without explicit authority.

## 6. PG Hub, remote governance and web API

Recover [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md), [Attention and Remote Coordination](../../../03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md) and Session 0007 T025–T026.

The owner wants a web interface where humans and authorized AI assistants can inspect projects and send governed instructions. Preserve the separation between local ProjectGovernance execution and a self-hosted coordination service called PG Hub. Reconsider the earlier disposition of SDP-Analyzer. Review these projects for reusable components without assuming a particular starting point:

- [Hans-Einar/SDP-Analyzer](https://github.com/Hans-Einar/SDP-Analyzer)
- [Hans-Einar/CodexRemote](https://github.com/Hans-Einar/CodexRemote)
- [Hans-Einar/SharedUI](https://github.com/Hans-Einar/SharedUI)

As local service contracts evolve, make room for an authenticated remote adapter. Document a minimal versioned API contract and the division of responsibility between SDPTool and PG Hub. Cover the following:

- Project and machine registration, Session, task and agent inspection, live execution status, event subscriptions, history and command receipts.
- Durable questions, owner replies, instructions to Project Leaders and targeted pause, resume and cancellation.
- Blueprint, model and verification inspection, revision-bound design decisions and optional ChatGPT integration through MCP.

Reuse typed governance operations, permission checks, durable reports, attention requests and receipts. The local runtime remains authoritative for execution and transitions. The hub owns routing, mailbox and delivery records. Bind commands to authenticated callers, authorized actions, the intended project, machine, checkout, assignment and expected revision. Use stable command IDs and idempotent handling. Distinguish queued, received, applied and rejected commands. Show offline or stale observations explicitly. Never report a queued stop as applied.

Preserve autonomous local work during network outages where dependencies permit. Exclude arbitrary shell execution. A remote assistant cannot impersonate the project owner or approve a design on the owner's behalf.

Record a proposed delivery sequence for the separate PG Hub backend and responsive web frontend. Keep full web development and deployment outside the current local implementation. Leave the other repositories unchanged during this assessment.
