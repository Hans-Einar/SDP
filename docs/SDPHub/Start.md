# Start SDPHub in its own local project

You are the first Codex agent for **SDPHub**. The owner starts you in a newly created local directory such as `~/git/SDPHub`. Work in that directory. Use Norwegian with the owner and English in project records. Lead the first design discussion with the owner as the system architect. This assignment covers local project setup, study, requirements, architecture, proposed SDL design and implementation planning.

## 1. Retrieve the source material

Read the complete [SDPHub-Mailbox-Concept.md](SDPHub-Mailbox-Concept.md) beside this file before setup. It incorporates the owner's 2026-12-27 clarification and supersedes the earlier storage proposal. Both files are under `docs/SDPHub/` on branch `docs/sdphub` of `Hans-Einar/SDP`. Read the two files at the same commit. If given a commit permalink use that SHA. Otherwise resolve the branch once and record the resulting SHA. Use GitHub integration or fetch just these documents. For example, with GitHub CLI and a branch link:

```sh
ref=$(gh api 'repos/Hans-Einar/SDP/commits/docs%2Fsdphub' --jq .sha) &&
  test -n "$ref" &&
  gh api -H 'Accept: application/vnd.github.raw+json' \
    "repos/Hans-Einar/SDP/contents/docs/SDPHub/SDPHub-Mailbox-Concept.md?ref=$ref"
```

For a pinned link, substitute its SHA directly. A raw file read or a temporary checkout outside the new project is also fine. Do not clone the SDP product into SDPHub or inherit its Git history. Keep the source references and a dated summary in the new mandate. Fetch the original text again from the pinned commit if needed.

Read these existing references selectively, starting with the ownership boundary and the implemented commands. Treat them as evidence about the other project. Its Activity, assignments, permissions and IDs stay there.

- [KB054](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) and [attention and remote coordination](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md)
- [Local controller](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/governancecontroller/README.md), especially inbox, attention, acknowledgements and coordinate, plus [ReportInbox](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/governance/inbox.go)
- [PG design decision memo](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Revision.md) and [supervision](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Supervision.md) for the boundary between proposals and working capabilities
- [Installation guidance](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/Toolkit/docs/Process-Installation.md), [SDPTool ownership](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/README.md) and [Activities](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/Activities.md)
- The SharedUI, ReceiptRegistry and CodexRemote references in the concept. Check the actual available SharedUI version and exports. For private sources use only authorized access. Document an inaccessible example and continue independently.

## 2. Bootstrap safely

1. Inspect the current directory, applicable instructions, Git root, status and remotes. If the directory belongs to an unrelated parent repository, do not write into that parent. Establish an independent local project in the owner-selected SDPHub directory. Preserve existing content and resume existing setup if this is a rerun.
2. For a genuinely new directory initialize local Git and select a working branch such as `design/mailbox-mvp`. Use the installed SDP tooling and its current help. For a fresh project inspect the `gh sdp install` preview and apply the scoped installation if valid for this new directory. Read its project instructions and conventions. Do not reinstall over an existing project, copy another project's ledger or invent installation receipts. If tooling or a prerequisite is missing, continue with a standalone design draft in the target and identify the exact bootstrap gap.
3. Follow the installed conventions for KanBan, Activity, Sessions and plans. Register the distinct SDPHub need once. Use the real project namespace and tooling to allocate identities. Keep a single initial Activity for the optional mailbox MVP and bounded Session plans with milestones. Never assume permission to activate PG execution. If a required identity or decision is unavailable, keep the corresponding record proposed.
4. Establish project-local handoff instructions. Finish each delivery with a scoped commit and verified push to the authorized SDPHub working branch when an authorized remote exists. Do not create a remote, choose its visibility, push to the SDP product or guess an origin. Without a remote, commit locally where possible and report the exact local SHA, working branch and pending publication. Respect existing local-only instructions. Never commit credentials or live mailbox data.

## 3. Owner direction to preserve

- SDPHub is a separate optional service and web client. A project links through SDPTool. The Hub owns one mailbox per enrolled project across Activities, branches, worktrees and machines. No live mailbox inside the project checkout. No GitHub dependency for messaging.
- SDPTool and PG function normally when never linked, temporarily offline or deliberately disconnected. Keep local reports, attention, permissions, approvals and execution authoritative. Preserve local handling of blocking questions. A Hub receipt is never execution approval.
- The Hub can serve people and agents before PG is connected. Distinguish the conversation, immutable individual messages, actionable requests, per-recipient read state, delivery receipts and local PG outcome. Present request states new, assigned, in-progress, on-hold and done as filtered views. Preserve timeline and reply links without a single ever-growing conversation document.
- Use SharedUI for the client. Plan main tabs Mailbox, Chat and Timeline with per-tab modes. Maintain a single selected thread, explicit recipient and draft across views. Show project, workspace, Activity, Session, branch and commit when available. Keep pinned context when active work changes. Make the compact phone flow a first-class scenario.
- Use Go for the proposed service and React/TypeScript for the proposed client as working assumptions. Compare alternatives only where they change an actual decision. No fork of SDP-Analyzer, CodexRemote, SharedUI or ReceiptRegistry.

## 4. Deliver a reviewable first design

Create a single English entry document linking the mandate, gap study, requirements, architecture, design, SDL sources where supported, and a lean implementation and verification plan. Keep decisions, proposals and demonstrated behavior distinct. Reuse records where possible.

1. **Study.** Identify which existing PG reports, questions and receipts can be projected unchanged. Compare stable Hub project identity with local device, checkout and run identity. Evaluate one canonical storage choice for immutable YAML messages and a segmented NDJSON event history versus a transactional store with portable export. Define crash behavior and recovery. Avoid dual writable histories.
2. **Requirements.** Supply acceptance criteria for standalone SDP and PG, Hub-only conversations, linked projects, lost replies, branch changes, simultaneous worktrees, cross-project isolation, per-recipient read positions, private content, stale actions and revocation. Define the first supported trust boundary and realistic offline limitations.
3. **Architecture and SDL.** Show the local adapter, Hub service, storage and SharedUI client. Model pairing, delivery, read and reply, stale context refusal and disconnect. Identify the sole writer for each fact, direction of each connection and who can approve an action. Validate proposed WORK and generate views where tooling supports it. Do not invent a RELEASE or present diagrams as runtime proof.
4. **SDPTool integration handoff.** Write a self-contained proposal for the SDP maintainer. Include proposed `gh sdp hub connect`, `status` and `disconnect`, pairing and revocation, persistence outside version control, JSON outcomes, command permissions, project identity, capability negotiation, offline behavior and replay-safe examples. Include a test proving a clean unlinked SDP installation makes no Hub request. Define the Hub-side endpoints and a fake client for contract testing. Do not implement an alternative SDPTool inside SDPHub or change the sibling repository.
5. **UX and API.** Include a concrete thread with a question, assignment, answer and history. Map desktop and mobile screens to actual SharedUI components, selections and modes. Define minimal versioned read/send/reply and event contracts. Describe how a future authenticated Codex or ChatGPT adapter could exchange messages without taking over execution authority.
6. **Milestones.** First demonstrate two identities exchanging one question and one reply in an isolated local Hub, with no GitHub or running PG. Then prove project enrollment with a simulated client, then the real separately authorized SDPTool integration. Show a PG report and a stale reply before considering remote start controls. State dependency, test, evidence and stop condition for each milestone. Keep push notifications, full remote control and broad dashboards for later.

## 5. Return to the owner

Verify the created links and all applicable document, management and model checks. Preserve unverified items as gaps. Report in Norwegian with the entry document, recorded source revision, changed files, checks, recommended first delivery, unresolved decisions and Git status. Present one concrete user journey and a short owner decision list.

Stop after the local bootstrap and design handoff for owner review. No application implementation, changes in other projects, live enrollment, network service deployment, issue publication, owner approval or model promotion is included in this first assignment.
