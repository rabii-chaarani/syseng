# Stage 8 native qualification analysis

## Graphical workspace on Linux, Windows and macOS

Use one SolidJS and SUID client, written in TypeScript and built by Vite.
Package the same static assets with the local Go workspace command for all
three operating systems. The system browser renders the workspace. Serve
assets from loopback only, without a public listener or external runtime
dependencies. The signed or installed engineer process mediates local
access to the authenticated broker. Keep Git and OpenSysML 0.13.0 as
local providers. Retain the existing Go 1.27.4 broker and project records.
The browser cannot write records or assert the engineer's identity.

The workspace owner maintains `SYSENG_ENABLE_WORKSPACE`. With the flag
absent or off the workspace route is unavailable. Enabling the flag grants
no authority. Remove it only after the native checks below pass and rollout
is approved. Preserve existing CLI and MCP operations in both configurations.

### Shared modelling analysis

Apply [QualifyNativeDesktop](../model/analysis/desktop_qualification.sysml)
separately to each installed target and project. Compare the existing CLI review
route with the graphical workspace using the same countdown timer. Retain
the CLI for existing deployments. Select the graphical route for the pilot
if it supports both starts and the checks below without changing the
existing authorisation boundary.

| Observation | Pass condition |
|---|---|
| New design and pinned repository | Each produces one complete model. In both runs a countdown from two ticks emits one alert on expiry and none on another tick. The examined repository stays unchanged. |
| Approval selection | Both presets, architecture alone, only scenario agreement, only final acceptance and an explicit empty selection request exactly the selected decisions. Absent settings default to human review. |
| Decision recovery | Replay a stale offer and attempt a settings change as the agent. Neither changes the saved policy or model. Reconcile a lost reply before continuing. Exercise both orders of policy change and settlement. |
| Model and implementation evidence | Follow the need to the expected result and the observation. Navigate from the expiry action to its function and back. A missing citation or a different revision produces a gap. |
| Failure | A failed, incomplete or stale check or an unexpected alert count blocks completion even with no approvals. Correct the input and repeat the affected checks. |
| Workspace interaction | Complete the [usability tasks](interfaces.md#workspace-usability-checks) on each installed build. Record keyboard, contrast and assistive technology results separately from engineer observations. |
| Installed routes | Compare the CLI and MCP outcomes and protected identity checks with the workspace enabled and disabled. Reject a caller without the required project role. |

Record the model revision, build identities, OS, browser, tool versions, project
policy and expected and observed outcomes for each row. With missing
evidence the verdict remains pending. A failed criterion takes precedence.
The [analysis controls](../tests/model/verificationcontrols/desktop_test.go)
exercise all three verdicts. They passed on macOS 27.3.1 arm64 with Go
1.27.4 and OpenSysML 0.13.0 for model `5f1dba5af32e`. Native workspace
qualification remains pending.

### Native viewer evidence

[Run 53104690450](https://github.com/rabii-chaarani/syseng/actions/runs/53104690450)
tested candidate `5dc4913b` with model `6dac64c3063e`, Go 1.27.4,
Node 26.13.1 and OpenSysML 0.13.0. Each job built the embedded viewer,
passed all 14 frontend tests without skips and exercised the model worker,
project settings, workspace pairing and draft analysis. The cross-file test
resolved a part to a definition in a separate package. The repository test
imported all 371 SysML sources and checked the system, workspace, broker
and UC01 workflow in the result.

| Runner | Full import | Result |
|---|---:|---|
| [Linux amd64](https://github.com/rabii-chaarani/syseng/actions/runs/53104690450/job/164445139278) | 52.62 s | Pass |
| [Windows amd64](https://github.com/rabii-chaarani/syseng/actions/runs/53104690450/job/164445139276) | 57.57 s | Pass |
| [macOS arm64](https://github.com/rabii-chaarani/syseng/actions/runs/53104690450/job/164445139046) | 121.47 s | Pass |

These are single-run test durations. Each viewer response contained
71,496,141 bytes. Equal length alone does not establish byte equality.
The jobs did not exercise a live agent session or interactive browser,
qualify Linux worker confinement, or establish end-to-end design completion.

## Existing desktop configurations

Revision A is for engineer review. The
[`QualifyNativeDesktop` analysis case](../model/analysis/desktop_qualification.sysml)
assesses whether a pinned native configuration has enough evidence to support
governed work. The two dispositions are to qualify the configuration after
its applicable criteria pass or hold it when a criterion fails or evidence
is incomplete.

The case tests three assumptions. The host and broker enforce the approved
authority boundaries. Planning preserves the durable request and its caller
boundary across interruptions. Generated artifacts match the selected model.
The approved baselines are the
[Stage 6 native deployment amendment B](model-history.md#native-deployment-amendment-b),
[UC03–UC05 stack revision C](model-history.md#uc03uc05-artifact-generation-stack), and
[Stage 7 interface revision A](model-history.md#stage-7-interfaces).

## How to evaluate a configuration

- Start with the target's shared deployment checks. Add the exact host profile
  for agent work or the engineer CLI for engineer work. Exercise UC02 on each
  authorized channel. For artifact work, add the target's adapter checks and
  the criteria for that use case. For UC05, add the selected language backend.
- Reconcile the inventory against the approved operations and every enabled
  project route in the effective profile. Cite the approved contract for an
  exclusion. Identify each required observation by its matrix row, criterion
  and scenario. Count each applicable ID once, including those awaiting an
  observation. A failed shared criterion holds every configuration that
  depends on it.
- A criterion passes after a complete, independent observation matches the
  expected result for that build and configuration. Record the criterion and
  fixture IDs, expected and observed outcomes, exact model and fixture
  revisions, Syseng build SHA-256, OS build and architecture, effective role,
  profile and policy, provider and tool versions and binary SHA-256 values, and
  the retained run or log reference. Record gaps in the capture with the
  affected criterion.
- For the analysis inputs, count distinct applicable criteria with confirmed
  passes and observed failures. An observed failure gives **Fail**, even with
  other evidence missing. Otherwise, an unconfirmed or empty inventory or
  missing observations gives **Pending**. A complete, nonempty inventory with
  every criterion passing gives **Pass**. Governed access requires passing
  native evidence and the applicable engineer approval.

## Native evidence matrix

| Native target | Scope | Required observations and sources | Exact build and effective configuration | Observation and retained evidence | Verdict |
|---|---|---|---|---|---|
| macOS Apple Silicon | Shared deployment | [Deployment and workers](#deployment-and-workers) | Pending | Pending | Pending |
| macOS Apple Silicon | Engineer CLI | [Engineer channels](#engineer-channels) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| macOS Apple Silicon | Codex Desktop | [Host authority](#uc15-host-authority) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| macOS Apple Silicon | Codex CLI | [Host authority](#uc15-host-authority) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| macOS Apple Silicon | Claude Code | [Host authority](#uc15-host-authority) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| macOS Apple Silicon | Model adapter, component structure and scaffold | [Model facts and artifacts](#uc03uc04-model-facts-and-artifacts) | Pending | Pending | Pending |
| macOS Apple Silicon | Go | [Source generation](#uc05-source-generation) and `go test` | Pending | Pending | Pending |
| macOS Apple Silicon | Rust | [Source generation](#uc05-source-generation), `rustfmt --check` and `cargo test` | Pending | Pending | Pending |
| macOS Apple Silicon | TypeScript | [Source generation](#uc05-source-generation), strict type check and compiled fixture | Pending | Pending | Pending |
| macOS Apple Silicon | JavaScript | [Source generation](#uc05-source-generation), Node.js ESM and TypeScript declaration consumer | Pending | Pending | Pending |
| Windows x64 | Shared deployment | [Deployment and workers](#deployment-and-workers) | Pending | Pending | Pending |
| Windows x64 | Engineer CLI | [Engineer channels](#engineer-channels) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| Windows x64 | Codex Desktop | [Host authority](#uc15-host-authority) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| Windows x64 | Codex CLI | [Host authority](#uc15-host-authority) and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| Windows x64 | Claude Code | [Host authority](#uc15-host-authority), native route restrictions, outage reports and [UC02](#uc02-planning-recovery) | Pending | Pending | Pending |
| Windows x64 | Model adapter, component structure and scaffold | [Model facts and artifacts](#uc03uc04-model-facts-and-artifacts) | Pending | Pending | Pending |
| Windows x64 | Go | [Source generation](#uc05-source-generation) and `go test` | Pending | Pending | Pending |
| Windows x64 | Rust | [Source generation](#uc05-source-generation), `rustfmt --check` and `cargo test` | Pending | Pending | Pending |
| Windows x64 | TypeScript | [Source generation](#uc05-source-generation), strict type check and compiled fixture | Pending | Pending | Pending |
| Windows x64 | JavaScript | [Source generation](#uc05-source-generation), Node.js ESM and TypeScript declaration consumer | Pending | Pending | Pending |

### Deployment and workers

Exercise authorized and denied connections on the protected Unix domain socket
or the local-only, ACL-protected named pipe as appropriate. Independently
observe the actual endpoint, authenticated role, and connection result,
including refusal of remote named pipe clients on Windows. Use
controlled fixtures to confirm that pinned providers run under the effective
device policy, that repository evidence matches the selected snapshot, and
that workers stay within their allowed scope and have neither project write
access nor broker or engineer authority. Record launched binary identity,
observed accesses and role requests, and the terminal state of the worker and
its descendants after cancellation. Check that the executable resolved under
the effective policy matches its pin on both targets. Include Windows case
handling and reparse points, and confirm that a failed identity check blocks
launch.
[Native deployment amendment B](model-history.md#native-deployment-amendment-b) ·
[Broker and provider contracts](interfaces.md#broker-and-provider-contracts)

### Engineer channels

Observe authenticated workflow and exact-draft review requests reaching their
respective channels. Use positive controls for authorized requests and observe
refusal and zero protected effects for the wrong role or channel. Check that
valid review decisions bind to the offered fingerprint and that a stale
decision preserves the accepted approval record. Capture the authenticated
channel identity, offer fingerprint, reply, and affected state.
[Engineer review and protected attempt reporting](interfaces.md#engineer-review-and-protected-attempt-reporting) ·
[UC01 verification](../model/verification/UC01_verification.sysml)

### UC15 host authority

Use a disposable project and positive controls for permitted read, write, and
execution routes. Independently observe the typed request fingerprint,
authenticated project, caller and role, attempt ID, actual route, policy and
step, decision, and ordered effects or blocker. At each effect, check that the
recorded pass still applies to that exact attempt, route and governing step.
Include a permitted first effect followed by a policy or step change that
blocks a later effect. Exercise a separate engineer edit denial after a UC15
pass and check for zero writes from the denied action. Check cataloged
follow-on reads, artifact application and execution under their own
applicable tool and step.

Exercise an alternate route and a wrong step separately and together. Cover
unavailable workflows, tools and brokers, and retries after conditions change,
including a retry whose original blocker clears while another remains.
Check that each denied attempt has zero requested effects and carries its
own applicable blocker. Require
independently verified route restrictions and attempt-specific outage reports
for the native Windows Claude Code profile. During broker outage, obtain the
attempt and missing prerequisite from independently available current
evidence.
[R-UC15-01–04](../model/requirements/UC15_requirements.sysml) ·
[VC-UC15-01–04](../model/verification/UC15_verification.sysml) ·
[Follow-on effects](interfaces.md#broker-and-provider-contracts)

### UC02 planning recovery

Run the authorized MCP and engineer CLI paths with an independent record of
the caller, project, request ID, accepted state, and public reply. Reconnect
using a known open request ID after selection, rule, and save blockers. Check
that rule retries use current rules and save retries retain the original
candidate. A failed save reports the blocker and current ID and keeps the
candidate private. Attempts from a different caller or project preserve
accepted state and withhold the private candidate.

Exercise interruptions before durable commit, after commit before broker
publication, and after publication before client receipt. Capture the actual
commit count, exact stored record and plan, authenticated owner and ID, and
request state, together with broker publication and authenticated client
receipt. In the successful delivery control, the durable commit precedes
publication and the received plan and ID match the saved record. A confirmed
failed save with a known open ID allows the modeled
retry. A matched closed ID refuses continuation with zero additional
commits. Keep the transport verdict pending where the approved meaning of
plan return under loss is unresolved. Route any required contract decision
through its earlier approval stage.
[R-UC02-02–04, 10–11](../model/requirements/UC02_requirements.sysml) ·
[VC-UC02-02–04, 10–11, 13–14](../model/verification/UC02_verification.sysml) ·
[Save workflow](../model/behaviour/workflows/UC02/UC02_save.sysml)

### UC02 prerequisite ordering

The analysis compares the previous separate cycle search and ordering pass
with ordering that stops when no remaining task is ready. The input is a
selected prerequisite closure with unique task identities in stable model
order. The criteria are a complete, reproducible order for valid inputs and
an incomplete result when some tasks cannot be ordered. The workflow
withholds candidate generation and saving in the incomplete case.
[Ordering analysis](../model/analysis/UC02_ordering_analysis.sysml)

OpenSysML 0.13.0 returned the expected complete order for shared
prerequisites and for a dense graph of 18 tasks. A blocked fixture returned
only the independent task and reported incomplete ordering. The focused
workflow trace for a blocked set with ready work confirmed closure without
generating or saving a plan.

For 18 tasks where each task depends on all earlier tasks, the previous
cycle search visited every decreasing path from every task. This gives
`2^18 − 1`, or 262,143 invocations of `CycleFrom`. In the revised workflow,
the ordering calculation takes 19 calls, including the final empty call.
These counts describe model operations. Native qualification for planning,
durable storage, authentication and reply delivery uses the evidence
criteria above.

### UC03–UC04 model facts and artifacts

Compare the pinned OpenSysML `api-json` export and standard-library reference
sidecar with independently derived facts for the selected model revision.
Cover scoped and qualified names, same-name definitions, and imported and
inherited types. For UC03, verify the exact folders, modules, internal parts,
interfaces and dependencies for a resolved component, a model-confirmed
empty category, and the report for an unresolved category or selection.
In both the new-component and existing-implementation
modes, observe creation, modification, renaming and deletion from submission
through completion for successful and blocked calls, including transient
changes later reversed. The read-only criterion requires complete capture
and zero writes to both the working model and source repository.

For UC04, independently derive the relative placements from owning
components, outermost first, followed by the selected component name. Check
exact modeled segments, portable paths, an empty valid scaffold, and a
blocked request with its reported cause.
[Generation stack revision C](model-history.md#uc03uc05-artifact-generation-stack) ·
[VC-UC03-01–04](../model/verification/UC03_verification.sysml) ·
[VC-UC04-01–02](../model/verification/UC04_verification.sysml)

### UC05 source generation

Compare the complete returned set of relative paths and exact bytes against
an independently prepared expected manifest for each target and language.
Exercise the working behavior with a truth table and a changed model. Check
distinct namespaces with same-name definitions, target-specific path
collisions, model-supported declarations and stubs, and reported remaining
work. For mixed, fully blocked, empty, and unusable inputs, check the exact
supported file set and the relevant blocker or unresolved work. Use the
pinned qualification tools for each row. For JavaScript, run the ESM imports
and check applicable `.d.mts` declarations with a TypeScript consumer.
[Generation stack revision C](model-history.md#uc03uc05-artifact-generation-stack) ·
[VC-UC05-01–03](../model/verification/UC05_verification.sysml)

## Existing evidence

| Evidence | Observation and scope | Retained reference |
|---|---|---|
| Stage 7 model recheck | The reviewed 30-file interface snapshot maps 23 typed connections. Its fixtures exercise role, scoped evidence, UC15 effects, and the UC02 public save and refusal projection at model level. | [Exact Stage 7 snapshot and check record](model-history.md#stage-7-interfaces) · [Interface checker](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_interface_contracts.py) |
| Apple Silicon FeatureGate example | The prior standalone experiment compared OpenSysML with generated Rust for four Boolean inputs, checked an explicit stub, and changed a modeled operator to observe the corresponding behavior change. | Prior local artifact `rust-codegen-example.Vy6GE6/feature_gate.sysml`, SHA-256 `e7b3b22ff851d2d4e343d28a28bd976227405e1460c143ea8a12dcc2a786605c` · `generated.rs`, SHA-256 `b0f9572dd4c3ba93be4fb1771e9b3c33f45af5585a99bb43f16459fefe09f66e` |
| Apple Silicon Rust comparison | The prior `sysml-v2-rs` v0.2.0 comparison planned two qualified `Widget` definitions and emitted only one. The example supplies a regression scenario for the approved generator. | [Stack decision and upstream reference](model-history.md#uc03uc05-artifact-generation-stack) · Prior local `/private/tmp/syseng-stack-evidence.LiZr7h/same-name.sysml`, SHA-256 `6f32be1dd59109876001bea65f1cbab7243cf530f9871423c6a97540cacad0a5` · `same-name.rs`, SHA-256 `10899c878f77463af5c7c2af7f7b05ae02c360226ad29fc4bc4008c726b4fc83` |

## Draft verification and approval

Plan revision A candidate 2 received technical clearance for drafting after
independent review confirmed coverage of the approved matrix, per-effect
authorization, planning reply loss, and transient writes. The engineer's
approval of Stage 8 is required before Stage 9.

The draft checks used OpenSysML 0.13.0 on macOS Apple Silicon.

| Check | Exit | Result |
|---|---:|---|
| [Whole-model validation](../tests/model/check_model.py) | 0 | All 164 files have MCI below 50. The analysis file scored 27. The 75,094 self-checks reported zero violations or unevaluated checks. Validation found zero warnings and zero invalid, duplicate or unused imports across 800 imports. |
| [Document queries](../README.md#document-queries) | 0 | The 11 UC01 coverage rows have satisfaction and verification links. The positive satisfaction query returned 57 rows. |
| [Traceability audit](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_traceability.py) | 1 | All 57 requirements have design and verification links. Implementation traceability is open because `src/` has no implementation sources and the model has no approved action-to-function binding format. |
| [Interface checker](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_interface_contracts.py) | 0 | 23 typed connections, 17 caller request types, 15 model fixture checks, and four UC02 planning dispatches passed. |
| [Analysis verdict exercise](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_desktop_qualification.py) | 0 | The complete case passed, observed failure took precedence, and incomplete, unconfirmed, empty, and omitted evidence stayed pending. |

Route a finding that changes an approved contract through that contract's
approval stage. Implementation traceability requires approval of the
applicable implementation and action-to-function binding work. The finding
and draft completion remain open at this review.
