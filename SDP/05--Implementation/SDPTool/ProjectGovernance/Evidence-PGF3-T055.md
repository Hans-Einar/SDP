# PGF3 T055 — first real log registration consultation

Session0007 S3/S6, Activity0008, PLAN-SDP-0018, 2026-12-21.
[Owner brief](https://github.com/Hans-Einar/SDP/blob/fc24b465a4db481a54e0cb3f141c301fdfeac31e/SDP/05--Implementation/SDPTool/ProjectGovernance/PG-Lab-Design-Pilot.md). First turn only.

## Scope and result

SDP sdp/pg-session-design at f60da5464ce4381c5094cabdae1d98e34a5ceeb7.
The coordinator built the three existing tools with Go 1.27.1 into the private
workstation cache. The untracked ledger lock was present at build time and
Go reports a modified checkout. No tracked sources differed. No installation
change. The controller negotiated Codex 0.179.0 and the three inspection MCP
tools with no model submission in the probe.

Hans-Einar/pg_lab test/pgf1-c2c2b-lifecycle at a2872072dfd5567d2e2e9385309ff2f0d7411604.
Commit 5c01d35a7482a70c1f42bd2df042e616b4babc9a contains only the new
pilot-log-registration area. See SDP/Discussion.md for the open design and
SDP/Consultation.json for the actual inputs, IDs, receipt extracts and hashes.
The lab follows its existing PGLAB conventions and Session layout. The lab did
not adopt the SDP product Activity or reuse the T054 workflow instance.

1. The coordinator authored KB-PGLAB-003, SESSION-PGLAB-0003 and
   PLAN-PGLAB-0003. S1/M1 requires independent review and owner acceptance.
   The controller message explicitly attributed to codex-coordinator-relay
   quoted the real mandate and supplied separate coordinator instructions.
   The message adapter binds through LocalController. The actor string on
   its --owner flag is attribution only. No human identity, approval,
   owner-only action or owner credential was supplied.
2. Controller-attributed invoke adopted the Session. Resume committed
   registration at revision 2. Session read shows active, current coverage,
   admission, unselected and no host execution. Provisional file names satisfy
   the nonempty binding requirement only. Review and rebind before selection
   if the design changes that scope. Selection would block quiescent rebind.
3. A native Project Leader ran with explicit skill 1.1.0 and coordinator
   MCP only. Host history shows the skill read and coordination_read. Zero
   work items there is consistent with a registered Session and no execution
   run. No Session mutation or host-request grant was supplied. The official
   Session view is separate. The controller delivered one completed answer.
4. Manual handoff to fresh native Codex CLI, read-only, gpt-6.1-sol medium.
   Its input included the exact leader answer, Session receipt, baseline
   observations and owner scenario. Host history confirms the Architect 2.1.0
   skill read and completed turn. SAD proposed atomic insertion with original
   receipt replay and a derived summary. Full pilot file digests were equal
   before and after both native turns. The coordinator then preserved the
   consultation outside the pinned Session inputs. Session read remained equal.

## Product gaps and recovery

- KB038. The default host connection ended with a scanner token too long
  during bound pre-send inspection. Exact response contents are unknown.
  The 1 MiB host scanner and exclusive coordinator inventory are relevant.
  The existing T053/codex-local launcher disables apps, remote_plugin and
  multi_agent for that process. With the same host version, MCP, state and
  message, the controller superseded the unsent bound thread and completed
  the replacement. No duplicate message or second leader model turn.
  The controller inherited gpt-6.3-astra xhigh for this one turn. Its launcher
  has no model/effort selection. No global settings were changed.
- KB052. Preparation supports SAD source pins but does not provide a native
  Session SAD launch. Session execution requires Master/Worker after
  admission. The coordinator relayed the handoff explicitly. This does not
  demonstrate automated SAD dispatch, direct ongoing role dialogue or delivery
  of an owner reply. Do not use a separate prepared run to bypass the Session.

Private state and full logs are under ~/.cache/sdp-workstation/T055 outside
Git. Reopen on the original workstation without replaying the launch.

```sh
op="$HOME/.cache/sdp-workstation/T055"
lab="$HOME/git/pg_lab/pilot-log-registration"
"$op/sdptool" "$lab" governance session-read --state "$op/state" --instance d276c55a-e44b-43d6-a1c2-6b4a88580f7f --json
"$op/sdp-controller" leader inspect --project "$lab" --state "$op/state"
```

Wait for identity lifetime, changed-measurement handling and required failure
guarantees. Separate permission is needed for any baseline code or initial
release. No domain NOW, WORK, retained Blueprint, formal assessment, owner
decision, Master, tests, independent review, acceptance or release yet.
