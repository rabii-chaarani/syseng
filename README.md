# syseng

## Model approval status

On 30 November 2026, the engineer confirmed final approval of all twelve Stage 5.2 lifecycle models for UC04 through UC15, as identified in the individual entries below.

- UC01 workflow order (Stage 5.1) approved by the engineer on 30 November 2026. [Workflow](model/behaviour/workflows/UC01/UC01_workflow.sysml)
- UC01 workflow state machine (Stage 5.2), revision `9bc023f`, approved by the engineer on 30 November 2026. Each instance evaluates one invocation through the approved workflow and retains its outcome and evidence. [Lifecycle](model/behaviour/state_machines/UC01_lifecycle.sysml) · [Focused verification](tests/model/check_uc01_workflow.py#L585)
- UC02 approved through Stage 4 by the engineer on 30 November 2026. The engineer approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC02/UC02_workflow.sysml) on 30 November 2026. Revision B received technical clearance for drafting. Rule retries read the current configuration, while save retries reuse the original candidate. Run the [focused call traces](tests/model/check_uc02_workflow.py) with `python3 tests/model/check_uc02_workflow.py`.

- The engineer approved the UC02 [Stage 5.2 request lifecycle](model/behaviour/state_machines/UC02/UC02_lifecycle.sysml) on 30 November 2026. Revision B received technical clearance for drafting. Each request retains its accepted evidence across retries and refusals. Run its [state-machine traces](tests/model/check_uc02_lifecycle.py) with `python3 tests/model/check_uc02_lifecycle.py`.

- The engineer confirmed UC03 approval through Stage 4 on 30 November 2026. The engineer approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC03/UC03_workflow.sysml) on 30 November 2026. Revision A received technical clearance for drafting. Each invocation evaluates the submitted model and selection and returns either all five memberships or its failure report. Run the [focused traces](tests/model/check_uc03_workflow.py) with `python3 tests/model/check_uc03_workflow.py`.

- The engineer approved UC03 Stage 5.2 revision A on 30 November 2026. See the [state report and diagram](docs/diagrams/UC03_lifecycle.md). Each invocation retains the result of one execution of the approved workflow. Run the [lifecycle traces](tests/model/check_uc03_lifecycle.py) with `python3 tests/model/check_uc03_lifecycle.py`.

- The engineer approved UC04 through Stage 4. On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC04_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC04_workflow.md) and [five focused execution traces](tests/model/check_uc04_workflow.py). Approval covers the action order only. Repository-wide validation and traceability findings remain under coordinating review.

- On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the modeled [UC04 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC04_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC04_lifecycle.md). The tested lifecycle file has SHA-256 `4a994947016a9717e51fd731ab057f7e5f9f5168250a2dcc729a56b8a0733dca` and MCI 48. The [focused lifecycle driver](tests/model/check_uc04_lifecycle.py) exited 0 across six traces, including an empty scaffold, simultaneous read and layout diagnostics, and a corrected submission. At approval, the coordinating chat was running the shared final validator for the repository-wide import audit. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC06 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC06/UC06_workflow.sysml) after reviewing the diagram and focused traces. Approval covers the action order only. The coordinating chat is tracking the outstanding repository-wide validation findings. Selection resolves before evidence collection. Comparison depends on the supplied symptoms and selected evidence, independently of gaps. [Workflow diagram](docs/diagrams/UC06_workflow.md). [Focused traces](tests/model/check_uc06_workflow.py) cover clarification, partial context and comparison support.

- On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the modeled [UC06 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC06_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC06_lifecycle.md), independently confirming lifecycle MCI 46 and verifying that the [focused lifecycle driver](tests/model/check_uc06_lifecycle.py) exited 0. Tested lifecycle file SHA-256 is `9d57fcf75efc853b084a9d95bbf52917912ea4270eb473d66d781e6fa1df1b4a`. The local repository-wide import audit timed out. The coordinating chat is running the shared final validator. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC05 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, Revision B](model/behaviour/workflows/UC05/UC05_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC05_workflow.md) and focused traces. Approval covers the action order only. The coordinating chat is tracking the outstanding repository-wide validation and traceability findings. Technical review cleared branching on the files supported by the request before generation. Check exact returned files, remaining implementation, blocked parts and corrected requests with `python3 tests/model/check_uc05_workflow.py`.

- On 30 November 2026, under engineer delegation, the coordinating chat approved the modeled [UC05 Stage 5.2 lifecycle, Revision A](model/behaviour/state_machines/UC05_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC05_lifecycle.md), confirming MCI 42 and independently running the [focused lifecycle traces](tests/model/check_uc05_lifecycle.py) (exit 0). Tested model SHA-256 `b6efe0a3edaa353723bf971b1405cbb9df4841bb335670efe725ca94c482de25`. The coordinating chat owns the shared final validator and repository-wide import audit. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC11 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC11/UC11_workflow.sysml), after reviewing the [workflow diagram](docs/diagrams/UC11_workflow.svg) and [focused traces](tests/model/check_uc11_workflow.py). Approval covers the action order only. An unresolved path affects both lists. Each resolved path retains its supported actions, with evidence gaps reported separately for update and run. The coordinating chat is tracking the outstanding repository-wide validation findings.

- The engineer approved UC12 through Stage 4. On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC12/UC12_workflow.sysml) after reviewing its [diagram](docs/diagrams/UC12_workflow.md) and focused execution evidence. Approval covers the action order only. Repository-wide validation and traceability findings remain open with the coordinating chat. Technical review cleared request-scoped assessment with a supported path per downstream effect, retained evidence across gaps, and a fresh assessment after clarification. Run the [focused traces](tests/model/check_uc12_workflow.py) with `python3 tests/model/check_uc12_workflow.py`.

- On 30 November 2026, the coordinating chat approved the [modeled UC12 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC12/UC12_lifecycle.sysml) under engineer delegation after reviewing the [lifecycle diagram](docs/diagrams/UC12_lifecycle.md), independently checking the lifecycle MCI of 43, and verifying that the [focused lifecycle driver](tests/model/check_uc12_lifecycle.py) exited 0. Tested lifecycle SHA-256 `f6c6305946c7efb51d494c40beb2b2d6e2187d7c4f8728c86cd0871bcd21d6fd`. The coordinating chat is running the shared final validator. The repository-wide import audit is pending, and implementation traceability remains open.

- The engineer approved the [UC12 Stage 5.1 R2 change-evidence workflow](model/behaviour/workflows/UC12/UC12_change_evidence.sysml) at model SHA-256 `c842ddf0f6697196df2385ec4c33646e378275d3c0737f2d4ddde47cb723e055` and reviewed patch SHA-256 `c39f30f881194dc2830943b2f3fea007633cec0af98d4b78386f37d6da666345`. The new workflow names unresolved change evidence, withholds disputed relationships and retains independently supported paths. It reuses the existing traversal and preserves the legacy workflow entry. The four focused controls, 11 legacy workflow traces, six legacy lifecycle traces and document queries passed. Whole-model validation evaluated 93,438 self-checks and 1,069 imports with zero findings. Stage 5.2 enriched-result retention and later interface and implementation binding verification remain open.

- The engineer approved the [UC12 Stage 5.2 enriched lifecycle](model/behaviour/state_machines/UC12/UC12_change_evidence_lifecycle.sysml) at model SHA-256 `3a19fbdc72e8d7b2d84a69a68b4f8857924c7746e8e108f9aefa0df081f22b2d` and reviewed patch SHA-256 `9845650ce47e4b6c711ed7316eb212841698356e9ef300455ce45aab30199a0d`. Each invocation retains one exact enriched report before choosing its terminal state. Clarification starts a new invocation. Three enriched cases and six legacy cases passed. Omitting retention left the invocation assessing. Whole-model validation reported 93,868 self-checks and 1,075 imports with zero findings. The Code Evidence architecture binding, interfaces and implementation traceability remain open.

- Under the engineer’s standing approval for reviewed use-case revisions, UC12 Stage 6 records the enriched invocation under [Code Evidence](model/architecture/subsystems/code_evidence.sysml) at model SHA-256 `91d7258cd09b3b9ac7de963aeafe3c6fd5c2cf438fee52b222337599b62298c9` and reviewed patch SHA-256 `516f2668aa3a02a7acb9c4f3de9d3fe4fa70f19de77d529d82ff50b0df354b2c`. The legacy and enriched lifecycles both use the existing workflow port and Operation Gateway boundary. The pinned ownership export and all 23 interface connections passed. Whole-model validation reported 93,910 self-checks and 1,076 imports with zero findings. The typed Stage 7 interface and implementation binding verification are the next gates.

- The engineer approved UC09 through Stage 4. On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved revision A of the [Stage 5.1 workflow order](model/behaviour/workflows/UC09/UC09_workflow.sysml) after reviewing the diagram and focused execution traces. Approval covers the action order only. The [workflow diagram](docs/diagrams/UC09_workflow.md) shows the main and alternate paths. Each invocation resolves its own selection and returns established counterparts, a clarification request, or a trace gap. Run the [focused traces](tests/model/check_uc09_workflow.py) to check both directions, stale results and scope indications.

- On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the modeled [UC09 Stage 5.2 lifecycle](model/behaviour/state_machines/UC09_lifecycle.sysml), revision B (file SHA-256 `9c383afb06fe7add74484e4dc65ae2ed77174c12747ebb2f695ca30c5d4a871c`). The coordinator reviewed the [lifecycle diagram](docs/diagrams/UC09_lifecycle.md), confirmed the lifecycle MCI of 47, and independently verified that the [focused lifecycle driver](tests/model/check_uc09_lifecycle.py) exited 0. At approval, the repository-wide import audit awaited the coordinator’s shared final validator after a local timeout. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC07 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under the engineer’s delegation, approved the [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC07_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC07_workflow.md) and the [eight passing focused traces](tests/model/check_uc07_workflow.py). Approval covers the action order only. The coordinating chat is tracking the outstanding repository validation findings.

- On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved the [UC07 Stage 5.2 modeled lifecycle, revision A](model/behaviour/state_machines/UC07_lifecycle.sysml), tested Git blob `8fdddf68fab5fb65589dd22bf337ba82b0b9d976`. The coordinator reviewed the [lifecycle diagram](docs/diagrams/UC07_lifecycle.md), confirmed the lifecycle MCI of 43, and independently verified that the [focused lifecycle driver](tests/model/check_uc07_lifecycle.py) exited 0. At approval, the coordinating chat was running the final repository-wide import audit. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC14 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC14_workflow.md) and seven passing focused traces and approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC14/UC14_workflow.sysml), revision B. Approval covers action order only. The coordinating chat is tracking the repository-wide findings recorded at handoff (UC08 validation and satisfaction links, and open implementation traceability). Technical review cleared fresh evidence requests after clarification and validation of each exact draft after correction. Run the [focused traces](tests/model/check_uc14_workflow.py) with `python3 tests/model/check_uc14_workflow.py`.

- Under engineer delegation, the coordinating chat approved the [UC14 Stage 5.2 lifecycle](model/behaviour/state_machines/UC14_lifecycle.sysml), revision B, on 30 November 2026 after reviewing the [lifecycle diagram](docs/diagrams/UC14_lifecycle.md) and independently confirming MCI 43 and [seven passing lifecycle traces](tests/model/check_uc14_lifecycle.py). Tested lifecycle file SHA-256 `249ea869aac995218969795f78cde4a9db14e5284152d754c6ca51791d51c6ea`. The coordinating chat owns the final repository-wide import audit. The traceability audit linked all 57 requirements to design and verification. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC13 through Stage 4 and approved the Stage 5.1 workflow order, revision B, on 30 November 2026. For each submitted change intent and repository state, Syseng identifies definitions requiring edits, distinguishes same-name definitions, and excludes affected elements that need no edit. Before the agent opens source, Syseng returns either the complete target set or an incomplete result identifying specific unresolved gaps. Each exact target returned includes its qualified name, definition location in the submitted state, and relevance. Either reply ends the invocation. The agent may follow the returned locations after a complete reply or clarify an incomplete request and resubmit for a fresh evaluation. On 30 November 2026 the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC13_workflow.svg) and focused execution evidence and approved revision B’s action order only. [Use case](model/use_cases/UC13.sysml) · [Requirements](model/requirements/UC13_requirements.sysml) · [Verification cases](model/verification/UC13_verification.sysml) · [Revision B workflow](model/behaviour/workflows/UC13/UC13_workflow.sysml) The coordinating chat approved the Stage 5.2 lifecycle plan A for modeling. The [modeled lifecycle](model/behaviour/state_machines/UC13_lifecycle.sysml), [diagram](docs/diagrams/UC13_lifecycle.svg) and [focused traces](tests/model/check_uc13_lifecycle.py) await final approval.

- The engineer approved UC10 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC10/UC10_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC10_workflow.md) and [14 passing focused traces](tests/model/check_uc10_workflow.py). Approval covers the action order only. At handoff, whole-model validation reported five documentation violations and five unevaluated connector checks in UC08. The traceability audit reported seven missing satisfaction links across UC08 and UC15 and an open implementation-traceability finding. The coordinating chat is tracking repository-wide checks.

- On 30 November 2026, the coordinating chat approved the modeled [UC10 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC10_lifecycle.sysml) under the engineer’s delegation after reviewing the [lifecycle diagram](docs/diagrams/UC10_lifecycle.md), independently confirming lifecycle MCI 45 and running the [focused traces](tests/model/check_uc10_lifecycle.py) with exit 0. Tested lifecycle file SHA-256 `e2992b9f071a52e33f361702cb583f709f3e0a50f6d618f3528db34f9a9a6e10`. The coordinating chat is tracking the repository-wide import audit in its shared final validator. The traceability audit found all 57 requirements linked to design and verification. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC15 through Stage 4 and approved the conceptual Stage 5.1 workflow order, revision B, on 30 November 2026. Under the engineer’s delegation, the coordinating chat reviewed the [workflow diagram](docs/diagrams/UC15_workflow.md) and [focused traces](tests/model/check_uc15_workflow.py) and approved the [encoded Stage 5.1 action order, revision B](model/behaviour/workflows/UC15/UC15_workflow.sysml). Syseng assesses each attempt and retry using its actual route and current conditions. A missing prerequisite or a bypass ends the attempt before any effect and produces an attempt-specific blocker report. Each effect requires a pass that still applies to that attempt, operation, route, approved workflow and governing step. Independent edit rules remain binding. [Requirements](model/requirements/UC15_requirements.sysml) · [Verification cases](model/verification/UC15_verification.sysml)

- Under engineer delegation, the coordinating chat approved UC15 Stage 5.2 lifecycle plan B for modeling. The coordinating chat reviewed the [lifecycle diagram](docs/diagrams/UC15_lifecycle.md), independently checked the state-machine MCI and [focused lifecycle traces](tests/model/check_uc15_lifecycle.py), and approved the [modeled Stage 5.2 lifecycle, revision B](model/behaviour/state_machines/UC15/UC15_lifecycle.sysml). Tested UC15 workflow, lifecycle, drivers and diagram snapshot SHA-256: `0e9bd4222200c034317d567befdb3e81746c30a61579b59e256f55c2a29631c7`. The coordinating chat owns the final repository-wide import audit. Implementation traceability remains open. The engineer approved a narrow Stage 5.1 encoding correction to retain repeated effect outcomes in order. The [focused lifecycle traces](tests/model/check_uc15_lifecycle.py) cover terminal capture and repeated outcomes.

- The engineer approved UC08 through Stage 4. On 30 November 2026 the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC08_workflow.md) and [ten passing focused traces](tests/model/check_uc08_workflow.py) and approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC08/UC08_workflow.sysml). Approval covers action order only. All three UC08 requirements have design and verification links. The repository-wide audit remains open on implementation traceability.

- On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved the modeled UC11 Stage 5.2 lifecycle revision B after reviewing the [lifecycle diagram](docs/diagrams/UC11_lifecycle.svg) and independently confirming the MCI scores and the [focused lifecycle driver](tests/model/check_uc11_lifecycle.py) exit status of 0. The tested [state machine](model/behaviour/state_machines/UC11/UC11_lifecycle.sysml) has MCI 48 (SHA-256 prefix `20a7c97adbb0`), and its [retained reply definition](model/behaviour/state_machines/UC11/UC11_reply.sysml) has MCI 36 (`bbba2904ec07`). Each submission runs the approved workflow once and retains its reply before classifying the independent update and run completeness flags. At approval, the repository-wide import audit remained unverified after the API-JSON export timeout. Implementation traceability remained open because `src/` had no implementation sources and the model had no approved action-to-function binding format. The coordinating chat owns the shared final validator run.

- On 30 November 2026 the coordinating chat, acting under engineer delegation, approved the modeled [UC08 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC08_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC08_lifecycle.md) and independently running the [focused lifecycle traces](tests/model/check_uc08_lifecycle.py). Tested state-machine SHA-256 `d44d57f8e6d698e6a4b1cd942eea31edcf66f96354c407188251078b082f0e48`, MCI 43. Eight instances and a missing-record fault injection passed. The coordinating chat is tracking the shared final import audit. The repository-wide traceability audit exited 1 on implementation traceability; all 57 requirements have design and verification links.

## Stage 6 architecture

The engineer approved revision A and authorized extending the authenticated
engineer CLI to direct UC02 and UC06–UC10 requests. The
[system composition](model/architecture/system.sysml)
connects the existing Codex and Claude Code hosts and the engineer CLI to the
[local broker](model/architecture/broker.sysml). Each approved lifecycle is
exhibited by the part that owns its invocation, request, or attempt.

Independent engineering review covered snapshot
`c02a2e8526f504b19e3805567ea1381c12fd7cbbed5854db3a939019c82630ba`.
The digest covers the nine architecture model files in path order, followed by
`tests/model/UC01_checks.sysml.txt`. Each entry includes the relative path, a NUL
separator, and the binary SHA-256 digest of the file.

| Broker owner | Workflows |
|---|---|
| [Design Control and Planning](model/architecture/subsystems/design_and_planning.sysml) | UC01 design workflow and UC02 continuing planning requests |
| [Artifact Generation](model/architecture/subsystems/artifact_generation.sysml) | UC03 component structure, UC04 repository scaffold, UC05 source generation |
| [Model Review and Execution](model/architecture/subsystems/model_review_and_execution.sysml) | UC07 design review, UC08 scenario exercise, UC10 linked verification |
| [Code Evidence](model/architecture/subsystems/code_evidence.sysml) | UC06 investigation, UC09 traces, UC11 test selection, UC12 change impact, UC13 edit targets, UC14 codebase modelling |
| [Operation Gateway](model/architecture/subsystems/operation_gateway.sysml) | UC15 admission and authorization of each effect |

### Native deployment amendment B

The engineer approved this [deployment amendment](model/architecture/desktop_deployment.sysml)
for macOS Apple Silicon and Windows x64 on 1 December 2026.

Independent review covered amendment snapshot
`691300fb08afc2fe43eaa2e0086ca4f3e827c51d5697b2a246b3829e44402bc8`.
The digest uses the Stage 6 algorithm over the broker and deployment model
files in path order.

| Native target | Go build | Protected broker IPC | Worker cleanup |
|---|---|---|---|
| macOS Apple Silicon | `darwin/arm64` | Unix domain socket in a protected directory | Process groups |
| Windows x64 | `windows/amd64` | Named pipe with a restrictive ACL and remote access disabled | Job Objects |

Build one cgo-free executable per target with Go 1.27.4. The broker,
MCP stdio adapter, and engineer CLI run as separate processes with authenticated
roles. Both builds use MCP Go SDK v1.8.0, `modernc.org/sqlite` v1.63.0 and
`modernc.org/libc` v1.80.1. The broker uses OpenSysML CLI 0.13.0, Git, and
revision-matched codebaseGraph evidence.
[Go releases](https://go.dev/dl/) ·
[OpenSysML release](https://github.com/Open-MBEE/OpenSysML/releases/tag/v0.13.0) ·
[SQLite platform list](https://pkg.go.dev/modernc.org/sqlite@v1.63.0) ·
[codebaseGraph platform scope](https://github.com/rabii-chaarani/codebaseGraph#quick-start)

Separate OS access controls restrict worker access to the project and prevent
workers from exercising broker or engineer authority. Stage 8 must verify
that pinned provider binaries run under the device policy, as well as
role isolation, worker descendant cleanup and pinned-path resolution.
Include Windows case handling and reparse points. Qualify the effective
Codex Desktop, Codex CLI, and Claude Code profiles on each target before
enabling governed project access. Native Windows Claude Code needs
independently verified route restrictions and per-attempt outage reporting
because its Bash sandbox is unavailable on native Windows.
[Windows named pipe security](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights) ·
[Windows Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects) ·
[Codex Windows sandbox](https://learn.chatgpt.com/docs/windows/windows-sandbox) ·
[Claude Code sandbox coverage](https://code.claude.com/docs/en/sandboxing#what-the-sandbox-restricts)

Both deployment profile evaluations, whole-model validation, the document
queries, and the interface checker exited 0 for amendment B. The audit
checked 797 imports and found zero duplicate or unused imports.
Traceability exited 1 on the existing implementation-binding finding.
All 57 requirements retain design and verification links.

Review the [system architecture](docs/diagrams/syseng-architecture.html),
[UC02 planning lifecycle](docs/diagrams/syseng-planning-lifecycle.html), and
[UC15 operation enforcement](docs/diagrams/syseng-operation-enforcement.html).
Whole-model validation and the document queries exited 0 for revision A.
All 15 focused lifecycle drivers passed. The traceability audit exited 1
on implementation traceability. All 57 requirements have design satisfaction
and verification links. The Go sources and action-to-function bindings are due
in later stages.

### UC03–UC05 artifact generation stack

The engineer approved stack revision C on 1 December 2026. Independent review
covered proposal SHA-256
`ef191e608834ef990acd753a217ab771886628509a990b74b37f8888448c6ffe`.

Use Go 1.27.4 and the pinned OpenSysML CLI 0.13.0 on both native targets. A
typed Go adapter reads the selected model snapshot through OpenSysML’s
`api-json` export and standard-library reference sidecar. Qualify the
experimental export against scoped model facts and independently readable parts.
[OpenSysML CLI](https://runtime.opensysml.org/reference/cli/)

- **UC03.** Use standard Go to return the selected component’s folders, modules,
  internal parts, interfaces, and dependencies. Return a failure report when
  any category is unresolved. An empty category requires model evidence.
- **UC04.** Use standard Go to return directory placements by appending each
  component name to its modeled owning components, outermost first. A valid
  scaffold may be empty. [UC04 workflow](model/behaviour/workflows/UC04_workflow.sysml)
- **UC05.** Return exact paths and file contents, identify remaining work, and
  preserve supported files when a model gap blocks another part. Applying a
  returned artifact is a separate authorized operation. [Interface catalog](docs/interfaces.md)

| Output | Generator | Qualification tools |
|---|---|---|
| Go | Embedded Go `text/template` templates and `go/format` | Go 1.27.4 with `go test` |
| Rust | Embedded templates with modules derived from model-qualified ownership | Rust 1.100.1 with `rustfmt --check` and `cargo test` |
| TypeScript | Embedded templates over resolved types and supported expressions | TypeScript 7.0.2 strict type checking, then compiled fixture execution |
| JavaScript | TypeScript emitter and esbuild v0.28.2 Go Transform API, with ESM `.mjs` and `.d.mts` for type-only interfaces | Node.js 26.13.1 LTS runtime tests and a TypeScript declaration consumer |

Keep `sysgo` v0.2.0 as a candidate for projects that explicitly use its
hexagonal Go layout. Keep `sysml-v2-rs` v0.2.0 for comparison. It passed the
Apple Silicon `FeatureGate` tests. In the same-name fixture, it planned two
qualified definitions and emitted only one because they shared a Rust name.
[sysgo layout](https://github.com/gaarutyunov/sysgo/tree/v0.2.0#generated-layout) ·
[Upstream Rust collision handling](https://github.com/haradama/sysml-v2-rs/blob/v0.2.0/crates/sysml-rust/src/generate/plan.rs#L374-L420)

Stage 8 qualification remains open on native macOS Apple Silicon and Windows
x64. Cover exact output paths and bytes, namespace collisions, executable
behavior, stubs, partial and blocked results, JavaScript module imports,
portable paths, and worker isolation and cancellation.

## Stage 7 interfaces

On 1 December 2026 the engineer approved revision A as rechecked against
Stage 6 deployment amendment B for the snapshot below. The
[interface catalog](docs/interfaces.md) maps the typed model ports to the
agent MCP tools, the engineer CLI, independent host observation, and the
broker's provider contracts. The engineer workflow channel carries direct
UC02 and UC06–UC10 operations separately from exact-draft review.

Independent engineering review covered rechecked snapshot
`8df1c2e9511e46a559d6c4975212d49de819da303c01d831830d4239a7434f19`.
Reversing the deployment model amendment reproduces the earlier reviewed snapshot
`717f9a5e80ae8453d4b48e9a41922295671e20e85abb6ef2f667dac73b32f49a`.
The digest uses the Stage 6 digest algorithm and sorts the architecture
model, interface catalog, architecture diagram, and the
[interface fixtures](tests/model/Stage7_interface_fixtures.sysml) and
[checker](tests/model/check_interface_contracts.py) together by path.

The successful amendment B whole-model validation applies to this model snapshot.
The interface checker and document queries exited 0 in the recheck.
The original interface review passed workflow and lifecycle replays for all 15 use cases.
Traceability exited 1 for the existing implementation-binding gap. All 57
requirements retain design and verification links.

On 4 December 2026 (Australia/Darwin), the engineer approved Stage 7
revision B for UC03 and UC06. The approved whole-model SHA-256 is
`974bae9c3cb94f3d276fcdd6b6d7dbb02fbbcd7125cb1dcf1024fbec73923901`.
The approved interface patch SHA-256 is
`fa2428762c040757e6e6c03ec51e3829ebb517fbaf0f57f7956d2108aaefadf1`.
The amendment establishes provider-owned snapshot resolution, invocation-bound
evidence exchanges, complete component evidence for UC03, and exact
model-entry and repository provenance for UC06. [Interface catalog](docs/interfaces.md#snapshot-resolution-and-evidence-exchange)

OpenSysML evaluated 93,098 self-checks with zero violations or unevaluated
checks. The import audit covered 1,062 imports with zero duplicate or unused
imports. The document queries, existing interface checks and four new
exchange identity controls passed. The generated Go overlay compiled the
repository and six focused Go packages passed. Provider implementation and
native qualification evidence remain open.

Under the engineer’s standing approval for reviewed use-case revisions, UC12
Stage 7 R3 adds the opt-in typed change evidence exchange on the existing
Code Evidence and Operation Gateway ports. The approved whole-model SHA-256
is `881c134df3ab7ee83c33ccd0ba2e1dbeaf4087488bd602064f604b36b9e497c1` and the
reviewed patch SHA-256 is
`07197e0a60480a975005f79572d46c16d34d82e06bf2c73e22752480ec541293`.
The existing assessment operation retains its contract. The enriched operation
binds comparison replies to the admitted base and head, reports unreachable
introduced relations, and retains independently supported paths.
[Interface catalog](docs/interfaces.md)

The 68 focused controls, independent replay, workflow and lifecycle traces,
interface checker and document queries passed. Whole-model validation reported
96,340 self-checks and 1,117 imports with zero findings across 234 SysML files.
Go generation, the default binding audit and native qualification remain open.

Stage 8 qualification requires independent evidence of the actual call route
and role, outage reports, and denied effects across enabled project routes on
each client profile for both approved targets. It also covers UC02 reconnect
and reply-loss behavior.

## Stage 8 focused analysis

On 1 December 2026 the engineer approved revision A at the snapshot below. The
[analysis case](model/analysis/desktop_qualification.sysml) evaluates one
native configuration at a time. The
[evidence matrix](docs/stage-8-qualification.md) records the required
observations, existing model and prototype evidence, and draft verification.
Native qualification is pending on both approved targets.

Review snapshot `08c54f099bb9d13c750536ceac3ba8a8dadbf3218967c18cc0c151ea21c041b9`
uses the Stage 6 digest algorithm over the analysis case, evidence matrix, and
[focused checker](tests/model/check_desktop_qualification.py) in path order.

## Stage 9 verification cases

Revision B links 59 cases to executable SysML procedures. The
[verification ledger](docs/stage-9-verification.md) records the 276 modeled
scenarios, their observed results, and the product evidence needed by all 60
cases. Execution files and fixtures are grouped by use case, with dedicated
folders for case-specific file groups.

On 1 December 2026 the engineer approved revision B at the snapshot below.

Stage 9 review snapshot `fb61e80398f2c87d9859efc629424631e32042a6e947152f229c8c8c67121ef8` covers the verification ledger,
all SysML model files, and the model-test sources and fixtures. It uses the
Stage 6 digest in repository path order.

## Document queries

Run the UC01 requirement coverage and positive satisfaction queries from the repository root with the full model loaded.

```sh
find model -type f -name '*.sysml' -print0 |
  xargs -0 sysml -warnings-as-errors \
    -run-query 'SysengUC01Queries::RequirementCoverage root=SysengUC01Requirements' \
    -run-query 'SysengUC01Queries::PositiveSatisfactions root=SysengModel' \
    tests/model/UC01_checks.sysml.txt
```
