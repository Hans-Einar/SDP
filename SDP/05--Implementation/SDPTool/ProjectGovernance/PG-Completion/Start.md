# Codex handoff — complete ProjectGovernance

Owner planning request, 2026-12-23. Read all linked packet files from the same commit. Use English for repository records and Norwegian for the owner conversation. This handoff is for planning and registration. It supersedes older continuation prompts only for this task. Preserve all recorded decisions and pending pilot gates.

**First assignment.** Reconcile the live project, register the missing KanBan work, create the new planned Activity with the supplied mandate, and prepare the Session plans and acceptance map. Return the actual records and the first unresolved decision. Stop before production implementation, launching workers, changing the pilot or making release decisions.

| Read | Use |
| --- | --- |
| [Mandate](Mandate.md) | Proposed full text for the Activity mandate |
| [KanBan packet](KanBan.md) | Five card drafts and twelve existing record reviews |
| [Session plans](Sessions.md) | Fourteen bounded contributions with three milestones each |
| [Design study](Design-Study.md) | Hypotheses, first vertical example and owner decisions |
| [Acceptance register](Acceptance.md) | PGF1–9, PG-A01–30 and twelve proposed additions |

## 1. Establish the current baseline

Use the owner's current local SDP working tree on the PG development line. This documentation branch contains an older product tree. Read these files via a pinned Git object or GitHub. Never merge this branch into the development tree to obtain the packet.

- Read live AGENTS instructions, SDP entrypoint and applicable planning, KanBan, Activity, Session, SDL and ModelGovernance guidance. Check Git status, branches, worktrees, active bindings, stores, holds and concurrent work. Preserve dirty files and unrelated changes. Record the scoped preflight verdict in the appropriate existing work record.
- The planning reference is [sdp/pg-session-design at f60da54](https://github.com/Hans-Einar/SDP/tree/f60da5464ce4381c5094cabdae1d98e34a5ceeb7). Start with [PLAN-SDP-0018](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/05--Implementation/SDPTool/ProjectGovernance/Plan.md), [T054 status](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/05--Implementation/SDPTool/ProjectGovernance/Completion-status-T048.md), [evidence](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1b.md), [design](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/04--Design/SDPTool/ProjectGovernance/Design.md), [acceptance](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/04--Design/SDPTool/ProjectGovernance/Acceptance.md), [adapter study](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/04--Design/SDPTool/ProjectGovernance/Execution-and-Remote-Adapters.md), [RoutineGovernance](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDP/02--Requirements/RoutineGovernance/Synthesis.md) and [Activity commands](https://github.com/Hans-Einar/SDP/blob/f60da5464ce4381c5094cabdae1d98e34a5ceeb7/SDPTool/Activities.md). Use the live versions when newer.
- Read Activity 0008, Session 0007, the latest pilot continuation including T055 if present, Session 0008 Blueprint decisions, the compiled-context study, current ProjectGovernance SDL models, relevant Go code and actual pilot evidence within access. Record the newest observed revisions and any unobservable parts. Never publish private pilot contents in public records.
- Classify each open obligation as delivered at a stated scope, partially demonstrated, missing, disputed or owner-held. Link evidence. Identify which interactions were native, manually relayed or simulated. Preserve the actual pilot owner decision as found. Agreement to plan PG never approves a pilot design.

## 2. Register the actual need once

Follow the [KanBan packet](KanBan.md). Resolve subject aliases to live IDs and reconcile all later changes. Use the current authority record for this owner's planning request. Record the request and its limits truthfully if local procedure requires a durable source. This handoff alone cannot authenticate the owner.

Read the current Activity catalog and event history. If the same new need has already been registered, resume that record. Otherwise create a **planned** Activity with the title and full body of [Mandate.md](Mandate.md), using the supported tool and current canonical namespace. Use real owner identity, resolvable source cards and systems, concrete references, applicable dependencies and minimal valid project-relative scope. Never authorize the repository root or an external pilot by default. Check the live mandate size and encoding constraints. If a shorter field is required, retain the full mandate in a linked local record and verify the binding.

Use the live equivalent of `sdptool "$project" activity list --json`, `activity read`, `activity create --request … --authority-source … --json` and `activity session create`. Read the local command guide first. Retain operation IDs and requests for honest retries. Refresh history, Activity event and descriptor pins for each new operation. Use authentic source paths relative to SDP. Never manufacture IDs, signatures, events or a decision.

**Resolve Activity 0008 explicitly.** Its earlier contribution already links Session 0007 and PLAN-SDP-0018. Preserve those records. Reconcile their remaining milestones and any current hosts or holds. Distinguish references to prior work from assigning the same work twice. Recommend either finishing the bounded predecessor or a documented hold and scoped transfer with a resume condition. Keep the new Activity planned while a conflicting active Activity exists. Do not automatically hold, complete, adopt, activate, rebind or retire anything. Explain the exact transition the owner needs to decide.

## 3. Prepare the roadmap and first study

Use [Sessions.md](Sessions.md) as a working input. Reconcile every proposed milestone with an existing authoritative plan or a missing bounded outcome. Apply the current typed planning contract, branch policy and registration procedure. Preserve the active plan and earlier decisions. For new outcomes create only the necessary planned records. Link canonical material into the six Activity phases. Treat architecture as an explicit deliverable under 04-Design with its own ArchitecturePlan coverage. SDL models remain governed and versioned at their canonical locations.

Give each proposed Session a usable written plan. Register planned Session documents for resolved, eligible work through the supported command, using actual plan and milestone references, phase contributions and predecessor records. Keep later conditional work as milestone proposals in the roadmap until legitimate references and selection exist. Do not generate empty placeholder records, claim execution coverage or allocate future Session numbers by hand. Preserve creation snapshots. Record the correspondence between these labels and live records.

Carry the [acceptance matrix](Acceptance.md) into one current register, reconciling newer evidence and later requirements. Begin the read-only baseline study as far as current authority permits. Produce a concise owner decision page with current state, actual missing behavior, recommended first route, alternatives, consequences and suggested next Session. Use [Design-Study.md](Design-Study.md) as input for discussion. Keep proposed mechanisms and thresholds distinguishable from accepted design.

## 4. Verify and report

Re-read the catalog, records and ledger after the operations. Check board/index consistency, source links, single ownership, duplicate IDs, all PGF and PG-A obligations, actual milestone references, protected holds and untouched pilot state. Run applicable management and document checks at the current revision. Review the diff, preserve unrelated files and follow the selected Git policy. Do not publish changes beyond existing authorization.

Report in Norwegian with links to the created or reused Activity, mandate, changed and retained cards, plan and Session IDs, actual milestone coverage, evidence gaps, validation outcomes and the next decision. Identify any unresolved record separately. Distinguish planning completion from product completion. Keep issue #61 and the external Hub project untouched.
