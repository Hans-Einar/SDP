# SDP agent · Optional SDPHub integration after WORK 00006

Owner direction · 2026-12-27 · Activity 0009 · C04-M3 review follow-up · SDP side only

**Assignment.** Work in the owner's existing SDP checkout on the PG development line. Reconcile the proposed SDPHub boundary with the current design and prepare the smallest implementable SDPTool integration contract for owner review. Preserve the local PG path. Keep this a design and planning task. Use English in the repository and Norwegian for the owner.

The earlier B1–B7 revision was delivered as WORK 00006. Do not repeat it or revert to 00005. Session 0031 T005 mentioned GitHub Issues as a possible first mailbox. The owner has since selected a GitHub-independent, Hub-owned mailbox. Record this as a later decision and preserve earlier history. The verified GitHub push rule for project deliveries still applies.

## Read first

1. [SDP decision memo](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Revision.md), [Session 0031](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Sessions/session-%230031--C04-Detailed-design-and-governed-SDL-delta.md) and [acceptance gates](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Acceptance.md#closure-evidence). These links pin the known SDP baseline at `d00c88a0574237a705589099f78f7dd0a0bad716`. Inspect current local work and subsequent decisions before making any change.
2. [Revised SDPHub mailbox concept](https://github.com/Hans-Einar/SDP/blob/5ccd07b0390f400472424ee70f306606b0e1803a/docs/SDPHub/SDPHub-Mailbox-Concept.md) and [the other agent's brief](https://github.com/Hans-Einar/SDP/blob/5ccd07b0390f400472424ee70f306606b0e1803a/docs/SDPHub/Start.md). Read the latter for the division of work only. Do not run its bootstrap instructions in SDP.
3. [KB054](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md), [KB052](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [remote coordination](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md), [controller operations](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/governancecontroller/README.md), [supervision](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Supervision.md) and [SDPTool ownership](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/README.md). Inspect actual local handlers and schemas before proposing new ones.

Read applicable project instructions and perform concurrent-work preflight. This review branch carries instructions only. Do not merge it or use its checkout as the product baseline. If newer work already covers this request, verify it and make only necessary amendments. Continue independent analysis if an input is unavailable.

## Decisions to preserve

| Owner | Responsibility |
| --- | --- |
| SDPHub, separate project | One authoritative mailbox per enrolled Hub project, message bodies, threads, assignment and read state, communication history, authenticated API, SharedUI client and a simulated SDPTool client. No mailbox in a source checkout. |
| SDPTool | Optional project link, local registration, credential access, capability negotiation, scoped outbound exchange and accurate connection status. A bounded delivery spool and replay keys may live in private application data. No second mailbox. |
| Local PG | Existing reports, attention questions, checked replies, grants, execution, verification and receipts. No mandatory Hub dependency at installation, startup, execution, recovery or local closure. |
| Owner | Selection of an exact design, execution authority, exceptions, pilot access and final acceptance. Chat text, delivery, read state and “done” on a message confer no such authority. |

A Hub can serve conversations without PG. An unlinked SDP project must work without a Hub account, service, credentials, network discovery or Hub requests. Preserve local CLI and MCP behavior and existing eligibility checks even when a linked Hub is offline. A legitimate outstanding question still holds its dependent assignment. Never turn network availability into a global PG gate.

## Work to deliver in SDP

### 1. Assess impact and assign ownership

- Check what is covered by KB052, KB054 and the current plan. Keep external Hub delivery separate. Register a distinct SDP-side connector contribution only if an actual gap warrants it, using live board IDs and normal history rules. Never allocate another project's identities.
- Record a concise decision delta against T005. Show changed and unchanged requirements, architecture, controls, model and tests. Use the current Session and authoritative records. Link a single **SDPTool integration handoff** from the owner decision memo so the Hub agent can read it by commit permalink.
- Keep WORK 00006 and its Blueprint as the reviewed baseline. A proposal outside the PG boundary may need only its own linked design. If proposed changes alter an SDL contract or behavior, identify the proper model owner and follow ModelGovernance within current write authority. Preserve existing checkpoints. If a new model write requires a decision, supply the proposed delta and its impact. Never carry over approval to changed inputs or imply owner acceptance.

### 2. Specify the smallest connector

Propose the following operations in the existing typed service and CLI conventions. Verify spelling and machine-readable result shapes. These are proposed commands, not commands to run against a live Hub.

```sh
gh sdp hub connect --url https://hub.example.org --project example-project-id
gh sdp hub status --json
gh sdp hub disconnect
```

Define the project lookup, explicit pairing confirmation, short-lived challenge, least-privilege device grant, negotiated capabilities and version mismatch behavior. Keep secrets out of arguments, Git, logs and review artifacts. Use an opaque Hub and project ID plus a local registration, device identity and distinct checkout IDs. Show how authorized worktrees share a registration, how an independent clone enrolls and how an unrelated repository with the same folder name stays isolated.

Status must distinguish unlinked, linked and reachable, offline, incompatible, revoked and local disconnect with revocation unconfirmed. Include last verified exchange, stale observation and pending delivery count. Local disconnect stops exchange immediately. A new link must never inherit stale commands, cursors or queued data for another binding.

### 3. Map communication to existing PG operations

- Identify the existing service entrypoint for each report, question, reply and disposition. Specify what may be forwarded by opt-in, with explicit redaction and source references. Keep detailed evidence local unless deliberately shared. Preserve project, checkout, Session, assignment, question, exact basis and operation IDs where applicable.
- Start with outbound status and report delivery. Propose a later authenticated reply for one open question. Separate the identity of the human answering from the linked machine. Never translate untrusted text or a sender label into an owner credential. The local service checks authority, question identity and current basis again.
- Distinguish queued, delivered, read, locally applied, rejected and uncertain. Handle retry after lost acknowledgement with one stable operation identity. Identical retries recover the receipt. Altered retries conflict. A stale remote answer after a local answer remains visible as a rejected message without a second action.
- Define who exchanges data, when and how failures are observed. Reuse the existing local controller. No monitoring agent, mandatory daemon, remote shell, direct file editing or dispatch from ordinary chat. Do not add a Hub login to the critical path of a local step.

### 4. Give both agents one compatibility target

If the SDPHub agent has already produced an integration handoff, compare it field by field and reference its exact revision. Otherwise publish an explicitly provisional SDP-side proposal now, without waiting for the other repository. State which party owns each interface and how revisions are negotiated. Use a single agreed wire contract when available. Do not silently invent competing authoritative schemas.

Include short, synthetic request and response examples for pairing, a status read, a PG question and a reply with a local receipt, plus stale and unauthorized replies. Include operation IDs, retry behavior, version, correlation, redaction and error outcomes. Specify a fake Hub for future SDPTool tests and the fake client expected from the Hub agent. Link fixtures by revision. Keep production endpoints and real credentials out of the examples.

### 5. Record acceptance and sequencing

| Case | Expected evidence |
| --- | --- |
| Unlinked and never enrolled | Normal local journey without Hub configuration or Hub network calls. No live mailbox files under SDP/. |
| Two worktrees, another clone and a second project | Authorized worktrees share a conversation. Worktree targets remain distinct. New clone needs enrollment. Other project cannot read the thread. |
| Offline or storage pressure | Normal local work and owner replies continue. Pending delivery and any gap are observable. No silent loss or automatic expansion of data sharing. |
| Reply races with local input, retry or branch switch | At most one applicable result under the correct revision. Repeated delivery recovers the same outcome. Stale input cannot redirect work. |
| Disconnect, revoke and relink | Local exchange stops immediately, history survives, outstanding revocation is honest and old data never crosses to a new binding. |
| Two clients and remote Steering | Identify the later live environment and evidence needed to show permitted reply, reconnect, receipt recovery and wrong-principal refusal. A simulated adapter or an inbox alone cannot pass this case. |

Keep C05-M1 independently runnable under its existing owner and admission gates, without a Hub. Preserve the seven planned implementation Sessions, current case ownership and PGF9/X12 obligations unless explicitly revised by the owner. Separate optional product deployment from required acceptance evidence. Leave remote Steering open until demonstrated or transferred by the owner with a named successor, accountable recipient, risk and resume condition. Do not assume that creating SDPHub completes the transfer.

## Return and stop

Validate changed records, references and applicable model or management artifacts. Distinguish design walkthroughs from tests actually run. Commit and push the bounded authorized planning delivery to the SDP working branch, verify it remotely and report any blocker honestly. Return a brief Norwegian summary, the exact handoff link for the SDPHub agent, changed records, unresolved decisions and the next independently permitted step.

Do not modify the SDPHub checkout, implement the connector, start an agent or pilot, enroll a device, deploy a service, change Activity membership, approve a design, merge or release. Stop for owner review.
