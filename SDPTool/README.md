# SDPTool — common project tooling

This is the owner-selected home for `sdptool`, the project-aware entry point for
SDP operations and selected SDL/SDUI services. Created on 2026-09-25. The directory
and [implementation plan](../SDP/05--Implementation/SDPTool.md) are delivered.
The Go executable supports saved design preview, project discovery and configured
plan viewing, typed navigation data and SDUI structural Markdown previews.

The original navigation feature assignment is
[KB-SDP-017](../SDP/KanBan/active/%23017--Proposal--sdptool-and-project-navigation.md).
The feature is designed in the [shared SDP process](../SDP/README.md), using
its five numbered phases and common Traceability/KanBan. Do not create a nested
SDP directory here. Source code stays here; the single phase/milestone plan lives
in SDP/05--Implementation.

SDPTool owns project discovery/configuration, command coordination, navigation
inventory and viewer adapters. SDL and SDUI retain their parsers, runtimes and
projection/export implementations. Prefer reuse of existing APIs/commands.

## Architecture and operation ownership

The [authored responsibility model](../SDP/SDL/ProjectGovernance/SDPTool/ArchitectureMigration/README.md)
and [code mapping](../SDP/Activities/Activity-0001--SDPTool-Restructuring/04-Design/CodeMapping.md)
describe the current boundaries. CLI and JSON invocation are adapters over typed
operations. Root command recognition/routing share cliCommands; governance CLI
and Session actions share [governanceapp](governanceapp/README.md). Action policy
is registered beside its handler, not repeated in Invoke. MCP capability grants
remain explicit and its response/retry framing has one implementation.

Domain services own validation and durable state. Do not implement an internal
call by constructing CLI arguments or parsing presentation output. Controller
children, external clients and SDUI programs retain their real process protocols.
Architecture tests include violating specimens; run them along with behavioral
tests when changing these boundaries. There is no migration-only adapter to reuse.
Activity creation/browsing remain future work; manual Activity documents are not
an implemented tool capability.

Current project operations:

```sh
sdptool /path/to/project discover
sdptool tree
sdptool view ip
```

An optional first path selects the project; otherwise use the current directory.
Recognition checks the selected SDP area, then its SDP child. Define validity
against the reconciled manifest contract, not directory existence alone. Do not
infer a parent project. Keep monorepo and separately checked-out projects equivalent.

For the existing tools, URI scheme and temporary-file lifecycle, read
[Current navigation and design preview](Navigation-and-Design-Preview.md).

## Navigation responsibility

The service must describe all supported groupable concepts and relationships as
tree nodes, not just UseCases. ViewPoint/phase groups, typed collections, individual
objects and supported relationship selections come from validated model facts.
Use stable identities and explicit selectable targets. Repeated relationships
need references/lazy expansion with cycle handling rather than pretending the
model itself is a tree. Produce documents on selection, without pre-rendering the
entire model. Exact wire format and command names remain to be specified.

The native XFMD SDP tab, its KanBan / SDL / SDUI subtabs, widgets and interaction
belong to `external:KB-XFMD-014` in XFMD's own process board. Its current
checkout/path is not required to resolve locally. No XFMD implementation is done from this workstream.
XFMD has its own SDP bootstrap; adoption and application implementation remain
owned by its workstream.
SDPTool provides the reusable producer services; XFMD supplies a native consumer.

## Installation ownership — owner decision 2026-09-26

Root SDPTool is the common Go entry point, including installation planning,
apply and forward recovery. gh-sdp is a thin client that verifies/caches the
prebuilt executable and delegates the argument vector. No separate Toolkit Go
product or retired shell runtime is needed on this path.

[Installation records](install/Records.md) define the implemented protocol.
[PLAN-SDP-0003](../SDP/05--Implementation/SDPTool/Installation/Plan.md) and its
[evidence](../SDP/05--Implementation/SDPTool/Installation/Evidence.md) record
Linux verification, signed test fixtures and disposable XFMD adoption.
The RP1 release selects v0.2.0 and a production signing key. Native Windows/macOS
acceptance remains outstanding. Live adoption evidence is recorded in RP1.
The [shared Toolkit data](../Toolkit/README.md) retains schemas, managed payload
and historical contract fixtures. The old executable installer/recovery path is
removed. Current installation and recovery use only the Go engine.

The [SDL-generated review](../SDP/04--Design/SDPTool/Installation/review/index.md)
reflects implemented activities. Runtime evidence remains separately linked;
a rendered diagram does not prove executable behavior.

## Implemented saved-file preview — P0-M1

The Go facade now implements the [producer contract](Contract.md). Build it once
from this directory, then use the prebuilt executable for document requests:

```sh
go build -o /desired/bin/sdptool ./cmd/sdptool
sdptool preview ../SDP/03--Architecture/SDPTool.design --output /tmp/design-preview
```

The local module replacements locate existing SDL/SDUI libraries in this checkout;
no Python parser or second language implementation is introduced. Tests run with
`go test -race ./...`. Discovery and view ip use the source-derived snapshot described in the contract;
direct preview works without project metadata.

## Project selection and viewer

```sh
sdptool /path/to/project discover
sdptool /path/to/project view ip --model DISCOVERED_SDL_ID --viewer /path/to/xfmd --sdl-tool /path/to/sdl
```

`discover --json` lists every discovered source, its path-derived ID and state.
Use those IDs with `--model`; no registration file or defaultModel is required.
Unfiltered `tree` includes the actual SDP file tree and all source models.
The [ecosystem catalog](../SDP/SDL/Catalog.md) documents model responsibilities;
source files and directories are the navigation authority.
The viewer command waits until that window exits to keep generated navigation
resources alive. Host options can also use SDP_XFMD, SDP_SDL_TOOL and SDP_MMDR.
`generate ip` remains later scope and never runs implicitly while viewing.

## Navigation services

```sh
sdptool /path/to/project tree --model DISCOVERED_SDL_ID
sdptool /path/to/project select --model DISCOVERED_SDL_ID --uri 'sdl-view://sdp-vnow/VP02?diagram=VP02-roots&target=main&consumer=xfmd' --revision SOURCE_HASH --output /tmp/selected-view
sdptool /path/to/project sdui-preview --model DISCOVERED_SDUI_ID --entry page --output /tmp/ui-document
```

Use the revision/targets returned by tree, not a hardcoded hash. KanBan nodes carry
current file paths, CardState and optional Scrum/Sprint grouping; SDL tree nodes
cover every catalog viewpoint and supported kind. Sessions has its own directory-derived navigation root and discovered capability.
Its nested documents use ordinary open targets; no registration is required.
SDUI preview currently delegates
the structural Markdown exporter; it does not imply interactive controls.

[Consumer examples and executable harness](Consumer-Examples.md) document the
producer boundary available to XFMD and other hosts.

## Installation and upgrade

The installation engine now owns read-only previews, saved-plan apply and forward
recovery. It uses no retired shell. Existing navigation/preview commands remain intact.
See [installation records and usage](install/Records.md) and the
[GIP implementation plan](../SDP/05--Implementation/SDPTool/Installation/Plan.md).

```sh
sdptool /path/to/project upgrade --manifest /path/to/adoption.yaml \
  --plan-output /tmp/reviewed-plan.json --json
sdptool /path/to/project upgrade --apply /tmp/reviewed-plan.json --json
sdptool /path/to/project upgrade --resume install-OPERATION-ID --json
```

The first command only previews. Local unsigned development inputs require
`--artifact FILE --allow-unreleased`. The default selects signed SDP v2.2.1;
--release or SDP_RELEASE may select another exact descriptor. Test-key inputs
record test provenance only. Native Windows/macOS acceptance is outstanding. Root-bound plans
cannot be applied to another project copy. Journals and backups are retained.

## Source-owned SDL composition

Discovered source headers select design-core/0.6 with its `.design` entry and declared
System. Tree, select, preview and ViewPlan use SDL's checked graph; dependencies
are authored as includes/path membership in source, never as a second file list.
Non-entry edits invalidate the revision and old selection requests. Generated
bundles include sources.json. Output guards protect every reachable source.
[Profile and commands](../SDL/docs/profiles/SDL-Source-Composition-Profile.md)
explain limits, fragment inspection and the Frontend pilot. Existing 0.5
sources remain supported; this does not migrate authored models or implement XFMD.

## Release logs

`sdptool release-log --all --output Releases` deterministically extracts every
versioned section of RELEASE-NOTES.md. Use --version X.Y.Z for one release and
--check to validate existing output without writes. Existing differing logs are
never overwritten. Unreleased content stays in canonical notes until release
preparation freezes it. See [ReleaseChecklist](../Toolkit/docs/ReleaseChecklist.md).

## Portable output

`sdptool tree` prints the navigation tree directly. `gh sdp tree` forwards to
that renderer when its selected engine includes this change. No json-tree.sh
filter or shell runtime is needed. `--json` retains machine-readable data for
XFMD, scripts and other clients. This checkout is not a published engine update.

The `presentation` Go package contains compiled-in adapters keyed by schema and
operation. Add an adapter to the registry for a new result; unknown routes remain
JSON. Human presentation does not change generated Markdown/SVG bundles.
See [output contract](Contract.md#output-presentation) and
[rollout requirements](../SDP/05--Implementation/SDPTool/Output/Plan.md).

## Bounded model governance

`sdptool [MODEL-AREA] model help` exposes local WORK, commit/restore, integration,
proposal/candidate/release and preliminary snapshots. No Git repository or SDP
installation is required. Read the [model workflow and limits](model/README.md).
## Discover and run an application

`sdptool PROJECT discover` lists explicitly declared SDUI applications as well as
source files. `sdptool PROJECT run --program ID` starts the selected application
from the project root. Projects opt in through `SDP/programs.json`; see
[Programs.md](Programs.md) for the contract and readiness limits.
Model releases are distinct from SDP tool releases and do not authenticate
implementation acceptance. Blueprint generation is a separate operation below.


Blueprint diagnostic generation is available through model create blueprint
with from/to refs, --entry, --task TASK.json and either --output DIR for a preview
or --catalogue SDP/Blueprints for immutable retention. Discover/tree automatically
expose the retained catalogue and its generated document targets.
See [producer contract](blueprints/README.md). Retained revision entries report
workState=unknown; revision-bound assignments expose their own lifecycle states.

## Blueprint consumer handoff

See [XFMD blueprint integration](XFMD-Blueprint-Integration.md) for current CLI/API
boundaries, lifecycle documentation and development-version testing.
## ProjectGovernance pilot

`sdptool governance` provides inspection and durable Maintenance runs through the
[shared core](governance/README.md), plus explicit Session binding, registration
recovery, checked ready-card selection and stage/hold inspection. The [MCP adapter](governancemcp/README.md) and
[app-server adapter](governancehost/README.md) support the separately built sdp-mcp
and sdp-controller. The [owner controller](governancecontroller/README.md) adds
bounded execution, steering, observed review and checked result publication.

PGF1-C2a Session selection prepares and commits ready-card/plan/history effects.
PGF1-C2b1 records revision-bound design/Blueprint assessment with checked recovery.
Unknown impact holds admission; changed design requires SDL WORK/design handoff.
PGF1-C2b2 binds no-design start/progress to the existing run/controller. Start commits
in-progress records before creating one ready run; explicit controller launch remains
separate. Progress consumes its assigned report/current candidate evidence and enters
verification. PGF1-C2c1 checks passing tests and an exact observed review before
disposition, preserving all selected contributions. PGF1-C2c2a completes eligible
no-design steps, moves whole cards, records partial contributions and releases claims after checked publication. C2c2b adds trusted owner gates, retained rework/dependency
progression and eligible whole-plan/Session closure. The explicit Session MCP adapter
uses the same core; `sdp-controller --instance` resolves the current committed
assignment and launch skills. Successor transfer, quiescent rebind and explicit leader host requests
have separate checks. [PGF3-C1b](governance/README.md#session-design-decisions-and-model-promotion-pgf3-c1b)
adds exact owner design decisions, a bounded launch brief, guarded design work,
replanning and verified model release at Session disposition. Check the current
assessment with `session-design-context` and verified model evidence with
`session-model-context`. MCP can inspect both. Only the trusted owner adapter
may decide a design or confirm the model release.
Full lifecycle/model gates, integrated verification and independent product review
remain in PLAN-SDP-0018. Development-source availability does not imply a published
installer or consuming-project installation.


## Discoverable operations and JSON requests

Use `sdptool actions --json` to discover supported operations and
`sdptool invoke --request -` for one JSON request on stdin. Human CLI commands
remain available. [Actions.md](Actions.md) documents schemas, local attribution,
path bases, nonzero JSON results and the current operation catalogue.


## Shared installation — Activity4 /2.3.0

The2.3.0 distribution makes the gh extension asset the canonical executable.
Run `gh sdp setup` once after extension installation/upgrade to register
`$HOME/.local/bin/sdptool`; later extension upgrades replace its target. XFMD0.11
uses that local path directly with capability checks, without gh/auth/network.
Use `--version --json` for the product version; `sdptool/0.2` remains the wire schema.

`gh sdp sdui preview`, `check` and `run` expose source preview/readiness and the
native prototype. The production engine embeds its native helper; no separate
helper updater is involved. For manual Linux CLI-only installations, native run
needs OS GUI runtime libraries (X11/Xrandr/Xcursor/Xi/Xinerama/Xxf86vm, OpenGL,
Wayland client/cursor/EGL and xkbcommon); the XFMD RPM declares these dependencies.
Static browsing does not need them. Details, conflicts and interrupted-update
recovery are in [the producer contract](Contract.md#shared-runtime-distribution--230).
