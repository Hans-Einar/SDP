# PG architecture and trust boundaries

| Field | Value |
| --- | --- |
| id | PLAN-SDP-0032 |
| project | SDP |
| state | active |
| PlanType | ArchitecturePlan |
| BranchPolicy | current |
| CommitPolicy | milestone |
| Systems | SDPTOOL, SDL |
| source | ACTIVITY-SDP-0009 · Session 0007 T060 · EVT-PM-SDP-000280 |

## Outcome and authority

Locate one authority for every transition. Decide where Go compiler queries, optional indexes, execution profiles and local steering attach to the shared service. Map deployment, trust, data lifetime and failure recovery before detailed design.

The owner authorized design preparation for review under the [mandate](../01-Mandate/Mandate.md). Follow the
[owner gate](../Decision.md) and [roadmap](../Roadmap.md) before selection.
Use the [baseline](../02-Study/Baseline.md) and [existing PGF plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
as inputs. Keep prior decisions, existing claim boundaries and the separate
pilot gate. No Hub implementation, issue #61, Ponsse, external deployment or release.

## Git policy and verification

Use the current development line `sdp/pg-session-design` with scoped milestone
commits. Recheck concurrent work, grants, card selection and candidate pins
before execution. No direct development on main or the handoff branch.
A PR, merge or release needs its own authority.

Draft delivered. The owner decision remains open. Follow the [case register](../06-Verification/Acceptance.md) for
checks and the [handoff rules](../Roadmap.md#handoff) for accepted inputs.
Record actual outputs, failed attempts, decisions and remaining risks under
the milestone with links to evidence in its phase. Refer design and code proof
to the affected system trace. Keep management transitions in the shared ledger.

## C03

**Architecture and trust boundaries** · 04-Design · Review draft

Lead — SAD. Inputs — C02.

Contributions — [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md), [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md), [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md), [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md), [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md).

Write the architecture delta under 04-Design. Map one owner request to one effect across service, controller, language adapter and model provider. Show exactly where a replay or forged grant stops.

**Progress** · EVT-PM-SDP-000289 · [Architecture](Architecture.md) · [SESSION-SDP-0030](../Sessions/session-%230030--C03-Architecture-and-trust-boundaries.md)

Mapped local control, four new logical units, source and model ownership and failure handling. M3 proposes one transition authority across three entrypoints. Architecture acceptance remains open.

### C03-M1

**Trace responsibilities.** Trace the real Go services, existing controller, model providers and persistence boundaries. Draw component, trust and failure boundaries for a complete assignment.

### C03-M2

**Compare boundaries.** Compare direct language adapters with optional SCIP acceleration. Specify source ownership, invalidation, portable facts, process isolation, grants, data exposure and the local steering API.

### C03-M3

**Choose contracts.** Publish an ArchitecturePlan outcome with chosen interfaces and alternatives, failure boundaries, retention and upgrade rules. Demonstrate on paper that terminal, MCP and scheduled use share one transition path.

**Stop or recover.** Reject designs with a second scheduler, ledger, model authority or privilege channel. Return ambiguous responsibilities to C02.

**2026-12-24 · Review revision** · EVT-PM-SDP-000294 · [Basis](Architecture.md) · [Owner decision pending](../Revision.md)

C03 clarified sole service authority, the controller observation path, isolated role writes, protected expectations and language adapters. Owner review pending.

**T006 · 2026-12-27** · EVT-PM-SDP-000300 · [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · [SDPTool integration handoff](SDPHub.md)

C03 assigns registration and outbound transport to SDPTool and the sole mailbox to SDPHub.
