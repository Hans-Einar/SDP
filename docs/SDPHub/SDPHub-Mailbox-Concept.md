# SDPHub · A project mailbox for people and agents

Revised concept · 2026-12-27 · [Codex assignment](Start.md) · [Original proposal](https://github.com/Hans-Einar/SDP/blob/cf0f02df1fd5f4e9b3195ef1e6cc22bd7100e18f/docs/SDPHub/SDPHub-Mailbox-Concept.md)

The owner selected an optional Hub connection through SDPTool. SDPHub owns each enrolled project's mailbox outside source checkouts. This replaces the earlier proposal for a writable mailbox under each project's SDP directory. Schemas, commands, storage layout and milestone details below are design proposals.

## First useful outcome

Open the project after several days away. Within one screen identify who reported what, which revision they inspected, who owes the next response and whether a requested action actually ran. Ask a follow-up from the same screen. A lost connection, different branch or repeated delivery must never create duplicate work or silently redirect a decision.

**SDP Mailbox** is a portable communication contract. **SDPHub** is an optional, self-hostable service with a SharedUI client. It owns one mailbox per registered project, whether or not PG is running. **SDPTool** links a local project to that mailbox. **ProjectGovernance (PG)** remains the authority for local work, admission and decisions.

## Connected and standalone behavior

| Mode | What works | What waits |
| --- | --- | --- |
| Standalone SDP or PG | Existing local plans, CLI, model checks, reports, questions, owner replies and execution under current permissions | Nothing depends on registering a Hub. No automatic Hub discovery or network calls. |
| Hub without PG | Inbox, threads, chat, assignment, read state and timeline | No implied PG controls or live status |
| Linked and online | Authorized exchange of selected messages and PG projections with local rechecks | Required owner decisions still need an authorized path |
| Linked and offline | Normal local work and local responses, with optional bounded retry of approved outbound events | Remote status is marked stale. Only work requiring an unresolved answer waits. |
| Disconnected or revoked | Normal standalone behavior resumes. Existing Hub history stays under Hub retention policy. | No further synchronization or automatic replay to a different Hub |

### Proposed SDPTool connection contract

These are **future command examples** for the SDP maintainers. Check actual CLI conventions before adopting names. The SDPHub agent designs and tests the service side with a fake client first.

```sh
gh sdp hub connect --url https://hub.example.org --project 'example-project-id'
gh sdp hub status --json
gh sdp hub disconnect
```

1. The owner creates or selects a project in SDPHub. The Hub supplies a stable opaque project ID and a short-lived pairing challenge. Display the verified Hub identity, project name, local project root, device and requested capabilities before confirmation. Use a protected interactive or device flow. Never put credentials in arguments, tracked files or logs.
2. On confirmation, associate the local project with the verified Hub ID and project ID in private user or machine configuration outside the source tree. Use secure credential storage for a separately revocable device grant. Link worktrees through a stable local registration, retain distinct checkout identities and require explicit enrollment for another clone. A branch, folder name, remote URL or copied configuration never establishes trust.
3. Make pairing repeatable. A retry for the same authorized binding returns the existing outcome. Switching projects or Hubs requires an explicit new binding. Scope retry queues and cursors to the original binding. Default to the minimum messaging rights. Enable local PG forwarding and remote actions independently.
4. Status shows configured identity, effective capabilities, last successful exchange, pending delivery count and unavailable or revoked state. Disconnection stops local exchange immediately even offline. Distinguish a removed local credential from confirmed server-side revocation. No deletion of shared history by disconnect.
5. Use outbound communication from the local adapter. Expose no arbitrary local command or filesystem endpoint. The adapter may keep a bounded private outbox of explicitly selected events and replay keys. It cannot own a second mailbox. Remote unavailability never changes local grants or disables normal SDPTool operations.

For a first demonstration, enroll two worktrees of Project A and a separate Project B. A sees one conversation across both worktrees, B cannot read it. A branch switch preserves the thread and marks stale decisions. Disconnect one client without deleting the thread or interrupting local PG.

## Existing boundaries

| Existing evidence | What to reuse |
| --- | --- |
| [Example sprint handoff](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Sprints/Sprint-001/Handoff.md) and [Sessions](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/Sessions/README.md) | Link summaries, decisions and durable work identity. Avoid copying an entire chat into a Session. |
| [ReportInbox](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/governance/inbox.go) and [controller commands](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDPTool/governancecontroller/README.md) | Existing report IDs and immutable receipts, attention questions, checked replies and combined coordination views. Reuse local services. |
| [Attention and remote coordination](https://github.com/Hans-Einar/SDP/blob/d00c88a0574237a705589099f78f7dd0a0bad716/SDP/03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md) | Local runtime owns execution. Hub mediates delivery. Keep remote clients optional and preserve offline work. Reconcile KB054 and KB052 before selecting work. |
| [ReceiptRegistry workspace](https://github.com/Hans-Einar/ReceiptRegistry/blob/c4c7d15f826b9ff9cbc6135ce151c5b2dc3062a5/frontend/src/shared-ui/workspace.ts) | Main areas, per-area modes, selected identity, and narrow/wide layouts. |
| [SharedUI](https://github.com/Hans-Einar/SharedUI/blob/bd4d44bdf0820c296c4afcbef2ee86cf86f7596b/README.md) and [CodexRemote](https://github.com/Hans-Einar/CodexRemote/blob/c3329fdc550e515166f805cfbb33425bbad73cb2/README.md) | Use supported SharedUI components. Borrow project selection and compact conversation navigation. No remote terminal, arbitrary file editor or dependency on the previous applications. |

## One conversation, different responsibilities

| Record | Owns | Must never imply |
| --- | --- | --- |
| Thread | Topic and related messages across handoffs | Authority to work |
| Message | Immutable sender, recipients, text, timestamp, reply link and source context | That someone has read it |
| Request | Handling of one actionable message, next responsible party and reason for waiting | Completion of a feature or a PG operation |
| Delivery | Per-recipient transport receipt and read position | Agreement or approval |
| KanBan and plan | Selected need, scope and delivery obligations | That a question has been answered |
| PG | Admission, execution, verification, owner decisions and resulting receipts | That a delivered message is a valid decision |

An informational message creates no work item. A question, review request or action request can open one request on its message ID. Two independent questions in the same thread can have different owners. Replies name the intended request. Show the most urgent open request and count in a thread list. Do not assign one mutable state to an entire conversation.

Request states are `new`, `assigned`, `in-progress`, `on-hold` and `done`. A hold records the reason, who is expected to act and a resume condition. A reply can satisfy a question without resolving every other request. Explicit resolution records an outcome such as answered, declined, withdrawn or superseded. A follow-up can reference the resolved request. Read/unread is per recipient. Inbox, sent, assigned to me, waiting for me, waiting for others and completed are views.

## Hub-owned storage

Use an application data root such as `<hub-data>/projects/<opaque-project-id>/mailbox/`, outside both the SDPHub source checkout and connected repositories. The Hub is the only writer of the shared history. The directory structure below describes a portable initial storage profile. A transactional database with a lossless YAML and NDJSON export is an alternative to evaluate. Choose one authoritative representation. The client never supplies a filesystem path.

Keep conversation bodies, event segments, read markers, pairing data, tokens, outbox entries and caches out of all source repositories. Store only deliberate project references in SDP records, such as an opaque thread ID and a reviewed decision summary. No implicit attachment of private material. Test backup, access restrictions and restoration before admitting real traffic.

| Relative path | Purpose |
| --- | --- |
| `Messages/2026/12/<message-id>.yaml` | One immutable UTF-8 document per message |
| `Ledger/000001.ndjson` | Append-only events with per-project sequence. Rotate bounded segments while preserving order. |
| `Views/` | Optional disposable indexes for thread lists, unread counts, search and last processed sequence |

One writer per project serializes commands. For the first version, write a validated message to a temporary path, persist it, then publish it under its final unique ID. Append and persist the event with ID and content digest before acknowledging. Readers expose only committed messages. A crash before the event leaves an invisible orphan. Retry from the same operation ID or quarantine the orphan. A crash after commit returns the existing receipt. Reject a conflicting retry. Detect a torn tail and never skip committed corruption. Derived views must rebuild without rewriting a single message.

The mailbox event log owns communication facts only. Keep the SDP ProjectManagement ledger and Traceability ledger authoritative in their own domains. References to them should carry stable IDs. If a request becomes a card, link the new card and request in both directions using the existing authorized management workflow. A status update should never generate a feature card.

### Illustrative message

```yaml
schema: sdp-mailbox/1
id: msg-01
thread: thread-01
kind: review-request
from: agent:codex
to: [agent:reviewer]
subject: Review the proposed first-write boundary
sentAt: "2026-12-26T14:00:00Z"
body: |
  Can the Worker change a protected file before completing orientation?
  Please identify the exact test or the remaining gap.
context:
  project: SDP
  activity: ACTIVITY-SDP-0009
  session: SESSION-SDP-0031
  branch: sdp/pg-session-design
  commit: 25c861b4c4b7415829be26e408bb06c1457e8910
  work: "29973936-d34d-4751-b15a-66c2d0f64a2b:00006"
```

The example is fictional. Server-side identity comes from an authenticated caller and constrained delegation. A client-supplied sender string cannot confer a role. Allow optional `replyTo`, request, plan, card, workspace, run, attempt, Blueprint digest and provider-neutral change-request references. Accept messages before a project has an Activity. Pin context when starting a thread and preserve per-message snapshots. A branch is a display hint. Exact revisions identify the reviewed basis.

### Abbreviated timeline

```ndjson
{"seq":1,"event":"message.sent","message":"msg-01","thread":"thread-01","opensRequest":true}
{"seq":2,"event":"request.assigned","request":"msg-01","assignee":"agent:reviewer"}
{"seq":3,"event":"request.started","request":"msg-01"}
{"seq":4,"event":"message.sent","message":"msg-02","thread":"thread-01","replyTo":"msg-01"}
{"seq":5,"event":"request.resolved","request":"msg-01","outcome":"answered","evidence":"msg-02"}
```

Real events also carry project, unique event ID, operation ID, recorded time and authenticated actor. Derive the current request state in the API. The original YAML stays unchanged. Delivery failures, read markers, assignments and PG receipts are different events. Restrict private read markers to their recipient. Order events by committed project sequence, never by workstation clock alone.

## SharedUI interaction

- **Project selector** — all authorized mailboxes for triage, one explicit destination for sending. Display last synchronization and unavailable projects.
- **Mailbox** — modes Inbox, Waiting for me, Sent, On hold and Done. Compact list with sender, subject, next actor, reason and age. Selecting an item opens its thread.
- **Conversation** — same selected thread and draft. Header shows project, Activity, Session, branch and revision. The composer always names the recipient and target. Preserve drafts across refreshes. Messages display sent, delivered and read separately when known.
- **Timeline** — show only meaningful events by default. A detail panel links the precise artifact, assignment and PG receipt. Make a full event view available for diagnosis.
- **Mobile** — list, thread and details are successive views with a reliable back action. Keep selected thread and scroll position stable on arrival of new data.

If another Activity becomes current while a message is being written, show both contexts. Preserve the original target by default for discussion. Require explicit re-selection and renewed checks for any action or decision on stale inputs. Never silently move the conversation to a different branch.

## Proposed API

Base path `/v1/projects/{project}/mailbox`. Resolve the path through an authorized registry. No arbitrary filesystem paths. Commands carry an operation ID for retry and the expected request revision for mutable transitions. The service derives caller identity, validates strict bounded payloads and enforces project and recipient permissions.

| Method and relative route | Contract |
| --- | --- |
| GET /context | Proposed target, observed revision, available recipients, source and freshness |
| GET /threads | Paged filters for box, state, assignee, Activity and cursor |
| GET /threads/{id}/messages | Paged conversation including reply and request links |
| GET /messages/{id} | One authorized message and its current derived status |
| POST /messages | Send a message or reply, returning a stable receipt. Repeating an identical operation returns the same result. |
| POST /threads/{id}/read | Advance my private read position through the displayed message only |
| POST /requests/{id}/transitions | Assign, start, hold, resume or resolve after checking authority and revision |
| GET /events?after={cursor} | Authorized catch-up after disconnect. Poll first. Add a live stream only if useful. |

A first implementation can serve synthetic projects through one local Hub without internet exposure. Add a pairing boundary for enrollment, grant status and revocation. Make delivery replay-safe across connections and isolate cursors per authorized project. Avoid concurrent writable copies. Remote clients must distinguish queued delivery, confirmed receipt and the result of any separate PG action.

## PG and agent integration

Use existing PG report or question IDs as source keys to prevent duplicate notifications on reconnect. Link a response back to the exact question through the authorized PG operation. The conversation remains readable if that operation refuses. Show a stale or rejected response and preserve the original pending need.

An explicit action such as “Request start” creates a typed request for PG admission. Ordinary chat is never an executable instruction. PG validates scope, ownership, permissions, model, plan and current revision, then returns a refusal, a wait or a receipt. A later verified outcome links to the same thread. Acknowledging the notification cannot complete the assignment. Never treat a generated reply as the owner's signature.

A later ChatGPT or Codex adapter may expose a small set of scoped tools for listing, reading and replying. Verify actual access, identity and delivery on the chosen client. A mailbox alone cannot wake an unconnected assistant. Keep a human-readable inbox usable without any AI service.

## Demonstration and exit criteria

1. With GitHub unavailable and no active Activity, create a question, assign it and reply from a second authenticated identity. A note leaves no task behind.
2. Open the same conversation through the inbox, chat and timeline. Show different read markers for two recipients and two independent questions in one thread.
3. Repeat a send after a lost response, interrupt between file and event writes, then rebuild the views. One committed message appears exactly once.
4. Switch branch during a draft. Keep the reviewed revision visible and reject a stale action. Verify that the live mailbox survives the checkout change.
5. With a simulated PG source, import a report and a blocking question twice. Show each once. Resolve the communication and prove that no job, card or release was completed by this action.
6. Verify that unauthorized projects and message bodies are absent from ordinary source commits, public review exports and unrelated agent context.
7. Confirm that a fresh standalone SDP project can do its normal work without Hub credentials, files, network calls or a running Hub. Repeat with a linked project during an outage.
8. Pair twice, link two worktrees, revoke one device and reconnect after losing a receipt. No duplicate mailbox, lost history, cross-project disclosure or duplicate PG effect. Test a local answer arriving before a stale remote reply.

## Next assignment

Use [Start.md](Start.md) for the first local design assignment. Keep KB054 as the existing SDP-side coordination reference. The Hub product owns its own project records. A separate authorized change to SDPTool will be needed to deliver the real client commands.
