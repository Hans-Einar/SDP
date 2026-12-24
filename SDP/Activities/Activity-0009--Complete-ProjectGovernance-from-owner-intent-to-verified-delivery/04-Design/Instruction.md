# C04 · Shared instruction example

[StepProgram/1 and expected outputs](Evidence/Revision/Instruction.json)
is a non-executable fixture for [ledger-demo](Analysis.md). C08 reads it
as input for role projection and compares the Worker prompt bytes, digest,
orientation and exclusions. C09 compiles the same semantics from the reviewed
step, checks both hashes and implements one action per pass. C08 needs no
C09 implementation. The fixture references fictional grants, an already
admitted task with verified baseline inventory and an external oracle. They
must never resolve in a real project. Operation 20 refreshes the inventory.

Scope is deliberately small. Canonicalize the program object alone as UTF-8
JSON with sorted object keys, no whitespace or terminal newline, no duplicate
keys, integer limits and ordered arrays as supplied. Use SHA-256. The
initial page is the exact unescaped prompt string in operation 10, 701
UTF-8 bytes. This fixture uses only ASCII keys. Bind its digest to the
attempt envelope separately. Prompt text is data. Only registered handlers
can consume typed operands. No shell instructions or writable program counter.

| Actor and reference | Required service check before handling | Expected output |
| --- | --- | --- |
| Worker · 10 | Resolve W1, binding, E1–E5 and page under read-only grant. Validate delivery, nonce and answers. | OrientationReceipt/1. Still read-only. |
| TrustedRunner · 20 | Independently resolve read-only G1 manifest under Manifest/1 with all required coverage. | Inventory/1 or a hold |
| Controller · 30 | Require both current receipts, all gates, valid fence and grant constrained to the single file. | FenceReceipt/1. The next write still checks the live fence. |

Check all IDs, operands, actor classes, registered profiles, budgets and
acyclic dependencies before any effect. Reconcile outstanding effects first.
Among equally eligible operations choose the least ASCII ID regardless of
input order. In the initial snapshot both 20 and 10 qualify. Select 10,
then 20 on a later invocation, then 30 only if both pass on the same basis.
A shared budget of one attempt means one Worker generation for this step,
with at most one execution of each operation. Bound each by the lesser of
its own limit and the remaining total. Reject oversize, unknown, duplicate,
missing, conflicting or cyclic input before dispatch.

The Session service derives eligibility afresh from committed evidence.
Invalidate a projection after a material SAD answer, owner decision, change
to task, grant, policy, WORK, Blueprint, evidence requirements or selected
build inputs. Fence affected attempts, reconcile effects and recompile against
the new basis. Reuse only explicitly revalidated independent results.
Changing the prompt alone must also fail the initial digest check.

Persist consumed attempts, elapsed budget including downtime, charged
resources and the no-progress counter across callers, leaders and restarts.
Reserve cost before dispatch and hold if consumption is unobservable or
unbounded. Count progress only for a new, relevant and verified fact,
answer or committed effect. Compare against the entire accepted set for
the step. Repeated logs, different timestamps, oscillation and identical
candidate content add nothing. With a trial limit of two, failure A then
restart then failure B stops before the next A in A–B–A–B. A genuine new
read result resets only consecutive stagnation. A valid owner wait consumes
no retries and permits no autonomous action. Only the owner can expand limits.
