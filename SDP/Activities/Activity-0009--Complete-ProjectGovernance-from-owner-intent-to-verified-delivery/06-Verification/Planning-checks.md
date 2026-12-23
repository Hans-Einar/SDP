# C00-M3 · Registration checks

2026-12-23 · baseline 38f6e29 · authority 2b570a6 · registration 6a17ae6

**Planning result.** The records support an owner decision. All product
acceptance stays open. See [coverage](Acceptance.md), the [decision](../Decision.md)
and [operation history](../01-Mandate/Registration.md).

| Inspection | Result at registration |
| --- | --- |
| ProjectManagement/validate.py | Passed. 85 cards, 63 management records, four lineage operations and 890 events. |
| Toolkit/scripts/validate_sdp.py and Git whitespace | Passed for the planning changes. |
| gh sdp . activity list, read, history and validate | Seven completed, 0008 active, 0009 planned. First eight catalog entries identical to the prior read. All six 0009 operations matched requests and receipts. |
| Management history | Byte-preserved prefix, 33 new events, unique IDs. Ledger SHA-256 `f63465f5cc5d01062b4cd2a4af9b7302da0bcbd7f51a6f097eef2eb39c2dc3d2`. |
| Identity and links | 14 contributions, 42 unique milestone headings and 51 rows with one lead each. All four generated Session snapshots verified by hash. All 12 registered milestone references and predecessor paths resolved. Local links in the added working text resolved. |
| Scope | Card states unchanged for retained records. KB050 remains at review, KB059 on hold, KB-SDL-006 untouched. No 0008, product, SDL, store adoption or system Traceability edits. |
| Pilot | Same revision 2 read result before and after planning. Same local head and eleven pre-existing lock files. No launch or write. |

The check compared the committed prefix, current ledger and CLI projections.
Immutable creation snapshots retain the tool's original literal hash character
in predecessor paths. The living Session links use percent encoding. No
native trial, product regression suite or separate agent review was commissioned.

## Separate installation finding

Both GitHub release channels, gh-sdp and the local SDPTool identify 2.4.0.
The tool revision is `52888aaf96c657c0d6656b104c9594e06f99d46f`.
The local binary and all 73 mapped source files matched the release descriptor.
All 15 discovery links resolved to the maintained Skills tree. This checkout
is the source project. No separate consumer installation receipt was observed.

Install and upgrade previews both stopped with `history: plan type changed`
(exit 3). The [installer history check](../../../../SDPTool/install/history.go)
encounters [MAINT-SDP-0004](../../../Maintenance/PL1/Plan.md) moving from
untyped payload 0.1 at EVT-PM-SDP-000039 to typed 0.2 at 000040.
The existing project reader permits that recorded adoption. A successful
consumer installation remains unverified. No forced install, historical
rewrite or installer change. Keep this separate from PG acceptance.
