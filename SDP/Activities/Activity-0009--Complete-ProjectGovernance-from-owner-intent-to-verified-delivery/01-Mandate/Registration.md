# Registration and recovery

[Session 0007 T060](../../../Sessions/session-%230007--Project_governance.md#t060--pg-completion-planning-authority-and-preflight) records direct project-owner authority.
The [pinned handoff](https://github.com/Hans-Einar/SDP/tree/eafdfd38ba8182c7ba3c5fe31ad3121c653b7b9c/SDP/05--Implementation/SDPTool/ProjectGovernance/PG-Completion)
supplied Start, Mandate, KanBan, five card drafts, Sessions, Acceptance and
Design-Study. The UTF-8 [mandate](Mandate.md) is byte-identical to its source
(6,817 bytes). The documentation branch was read as data. The working
product baseline is 38f6e29c. No branch integration.

The CLI rejected the first request because KB-SDP-066 had not yet been
written. It produced no event. The [refused request](Operations/refused-before-cards.json)
is retained for provenance only. Registration succeeded after board creation
with a new operation and fresh history pin. The first descriptor cited the old
plan without a contribution. The [admission rule](../../../../SDPTool/activities/admission.go)
also tests plan paths. The planned descriptor was therefore updated before
selection to retain Session 0007 as prior discussion and use only the three
new study-to-design plans as explicit contributions. See the [decision](../Decision.md).
No authority moved. Activity 0002 is a completed dependency. 0008 is an
ownership decision, since a completion prerequisite would preclude a hold.

## CLI operations

Requests were run via gh sdp 2.4.0 from the project root using the Session
path relative to SDP as authority source. Each row retains the exact UUID,
expected revisions and returned pins. If the outcome is uncertain, read
history and recover the matching operation. Replay only the identical
authorized request with its original UUID. A changed operation must reread
catalog, event and descriptor pins. Do not replay this list as setup.

| Action | Operation | Receipt | Management event |
| --- | --- | --- | --- |
| create | [73ab887c-f6ad-42e4-b014-5be8989957d2](Operations/create.json) | [ACTIVITY-SDP-0009](Operations/created.json) | EVT-ACTIVITY-SDP-73AB887CF6AD42E4B0145BE8989957D2 |
| update | [35c287f3-9b93-40aa-9152-a4f2f8f8cc4c](Operations/update.json) | [ACTIVITY-SDP-0009](Operations/update-result.json) | EVT-ACTIVITY-SDP-35C287F39B9340AA9152A4F2F8F8CC4C |
| C01 | [c49144b1-1ed5-4133-9cc6-1866ca74763c](Operations/C01.json) | [SESSION-SDP-0028](Operations/C01-result.json) | EVT-ACTIVITY-SDP-C49144B11ED541339CC61866CA74763C |
| C02 | [7ccc563a-0d06-44b3-b149-918984ba97b9](Operations/C02.json) | [SESSION-SDP-0029](Operations/C02-result.json) | EVT-ACTIVITY-SDP-7CCC563A0D0644B3B149918984BA97B9 |
| C03 | [9a9126ad-f8ae-4a87-8d87-1ceb1d2f54ff](Operations/C03.json) | [SESSION-SDP-0030](Operations/C03-result.json) | EVT-ACTIVITY-SDP-9A9126ADF8AE4A878D871CEB1D2F54FF |
| C04 | [741ba5aa-77cf-454f-b533-167d3dfb755d](Operations/C04.json) | [SESSION-SDP-0031](Operations/C04-result.json) | EVT-ACTIVITY-SDP-741BA5AA77CF454FB533167D3DFB755D |

The [card register](Cards.md) resolves EVT-KB-SDP-000481 through 000501.
EVT-PM-SDP-000279 through 000283 create PLAN-SDP-0031 through 0035 in order.
EVT-PM-SDP-000284 updates the active PLAN-SDP-0018. All use the shared
[management ledger](../../../ProjectManagement/Ledger.ndjson). The four
creation snapshots remain as written under Activities/.sessions. The living
documents add sequence roadmaps, milestone anchors and escaped predecessor
links. No new execution store, Session binding or Traceability event.

## Owner switch and scope extension

[Request](Operations/switch-0008-0009.json) · [Receipt](Operations/switch-0008-0009-result.json) · [Scope](../Decision.md#extended-instruction--2026-12-23)

The adopted store was idle. The switch committed both events atomically.
Session 0007 is paused with 0008. No execution binding or 0018 membership
was moved. The successor leads planning under its own registered plans.
