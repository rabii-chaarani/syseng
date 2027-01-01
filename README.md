# syseng

See [Codex Cloud setup](docs/codex-cloud.md) for the Linux development toolchain, codebaseGraph, AST Metrics, and Ponytail.

## Graphical workspace

The SolidJS and SUID client shares one workflow map and list on Linux,
Windows and macOS. The [workspace sequence](model/behaviour/workflows/UC01/UC01_workspace_order.sysml)
groups **5.1 Workflow order** and **5.2 Model workflow state machine**
under **5 Behaviour**. Planning and implementation follow final validation.
Scenario agreement is a separate approval point within validation.

Build and test the embedded client from the repository root with Node,
npm and Go 1.27.4.

```sh
npm --prefix src/Syseng/workspace ci
npm --prefix src/Syseng/workspace test
npm --prefix src/Syseng/workspace run build
go test -tags workspace ./tests/workspace
```

For a layout preview, run `npm --prefix src/Syseng/workspace run dev`.
The preview lets you explore the map and change a draft selection. It has
no broker connection and cannot save changes.

### Connected workspace

The `workspace` build tag embeds the compiled assets. With
`SYSENG_ENABLE_WORKSPACE=1`, an authenticated launcher calls
[`ServeWorkspace`](src/Syseng/workspace_host.go) with an enrolled project
engineer. Open the one-use local link returned through the launch channel
and keep it out of logs. Reopening the workspace requires a fresh link.

- **Approval points** shows all 15 decisions. Human approval selects all
  points. Autonomous selects stakeholder needs and use cases. Select any
  combination or choose **Clear all** for zero human reviews. The two
  Behaviour steps are independently selectable. Validation still applies.
- **Save changes** requires an independent engineer confirmation channel
  and an idle project. Without that channel, settings are read-only.
  A stale revision requires a refresh before saving.
- **Traceability** supports action-to-function and function-to-action
  lookup when the launcher supplies a protected UC09 lookup and enables
  both `SYSENG_ENABLE_TRACE=1` and `SYSENG_ENABLE_REVIEW_EVIDENCE=1`.
  Enter the model snapshot, model entry, repository snapshot and endpoint.
  A missing link is distinct from a request to clarify the endpoint.

The installed launcher, native platform qualification and end-to-end design
execution are pending. The saved policy does not yet drive existing standalone
designs. The browser alone cannot authorise a decision.

## Model approval status

- Technical review cleared the [portable workspace and qualification plan](docs/stage-8-qualification.md#graphical-workspace-on-linux-windows-and-macos)
  for isolated development at `8ecafaec3ff8`. The same browser client
  targets Linux, Windows and macOS. Native qualification remains pending.

- The [Stage 7 workspace messages](model/architecture/interfaces/workspace.sysml)
  at `5f1dba5af32e` separate workflow requests from protected changes to
  approval settings. The [catalog](docs/interfaces.md#graphical-workspace)
  includes the usability checks. The generated contract comparison covers
  the optional settings reply separately from the installed CLI contract.

- The [graphical workspace](model/architecture/agent_clients.sysml) is an
  optional [engineer client](model/architecture/system.sysml) on Linux,
  Windows and macOS. The same SolidJS and SUID interface runs on all three.
  Its review and workflow ports connect to the broker.
  Design Control owns the decisions and Project Records serialises updates.
  The interface audit checks both paths, including a crossed CLI endpoint.
  The engineering decision review cleared this revision. The engineer
  directed autonomous advancement through the remaining stages.

- The [decision lifecycle](model/behaviour/state_machines/UC01/UC01_project_decision.sysml)
  passed technical review at `de7a7f5652b1`. Its [event traces](tests/model/verificationcontrols/project_decision_test.go)
  exercise both orders of a policy change and a save. When a write is
  uncertain, Records must resolve it and apply subsequent policy changes
  before further advancement.

- Stage 5.1 technical review cleared the [project approval routes](model/behaviour/workflows/UC01/UC01_project_review.sysml)
  and [simulation order](model/behaviour/workflows/UC01/UC01_completion_order.sysml)
  at `cc63fa4e3d97`. The [OpenSysML controls](tests/model/uc01open/project_approvals.sysml)
  exercise the model. Product execution remains pending.

- [Approval and completion cases](model/verification/UC01_verification.sysml)
  cover default, custom and empty selections in both journeys, including
  independent scenario and final decisions. [Trace cases](model/verification/UC09_verification.sysml)
  and [examination cases](model/verification/UC14_verification.sysml) cover
  absent, stale and incomplete evidence. These extensions await product runs.

- [Stage decisions](model/requirements/UC01_requirements.sysml),
  [trace navigation](model/requirements/UC09_requirements.sysml) and
  [read-only examination](model/requirements/UC14_requirements.sysml)
  require current evidence for both starting points. The engineer controls
  the project selection. No selection removes the simulation requirement.

- [New design](model/use_cases/UC01.sysml) and [existing code](model/use_cases/UC14.sysml)
  share one project approval selection and [inline traces](model/use_cases/UC09.sysml).
  When the engineer changes the selection, pending offers expire and newly
  required human reviews reopen affected automatic decisions.

- The engineer approved the [revised stakeholder needs](model/needs/needs.sysml)
  for the initial release (N4, N6 and N17, [SYS-17](https://linear.app/syseng/issue/SYS-17)). One graphical
  workspace supports new designs (UC01) and existing codebases (UC14),
  with two-way tracing (UC09) available in both. Other standalone workflows
  are outside this release. Their models and existing protections remain.
- Each project starts with human approval at every stage. The autonomous
  preset selects needs and use cases. The engineer can customise either
  preset, choose scenario agreement independently of final acceptance, or
  select no approval points. All selections retain validation, simulation
  and traceability. Existing builds retain their current review behaviour.

- For [SYS-14](https://linear.app/syseng/issue/SYS-14), the engineer approved [Stage 3 amendment S3 to R-UC01-09](model/requirements/UC01_requirements.sysml) (file SHA-256 `06ae3bb3fcb78c50a1697000039431d3dda1d8e5aa257b050972c9ed6705cbf4`) and gave standing approval for subsequent modeling stages in this scope. The protected review records agreement on the current assembly and scenario terms. The five existing stage decisions remain in force. Scenario agreement and final acceptance each require a separate authenticated engineer decision.

- The engineer approved [UC01 Stage 2 amendment S2](model/use_cases/UC01.sysml) for [SYS-14](https://linear.app/syseng/issue/SYS-14). The approved use case (SHA-256 `9ab4091ff3143dc8bc07ceb32e8b5a2be3255129837273dedacb5ecc34f8aac5`) adds a separate protected review of simulation scenarios after ordinary stage approvals. Corrections to scenario terms preserve the recorded stage decisions. Final acceptance remains a separate engineer decision.

- On 26 December 2026 the engineer approved UC01 Stage 6 revision B (patch SHA-256 `4f7cb1565f6b2d65564334ada66ca151a11d9bee43779efda7ce7a8b75d7dd50`). [Design Control](model/architecture/subsystems/design_and_planning.sysml) owns standalone reviews. [Project Records](model/architecture/subsystems/project_services.sysml) retains draft bytes, validation results and decisions outside the project. The [ordinary macOS profile](model/architecture/desktop_deployment.sysml) separates human approval from agent submission without managed model protection.

- On 25 December 2026 the engineer approved [UC01 Stage 2](model/use_cases/UC01.sysml) at SHA-256 `4920ebdc88f18005d9c33c57ce6330585762ececfdb1c658844dc470fc196317`. The agent drafts each stage from the engineer’s answers and revises it on request. Model protection is separate. Validation and the engineer’s approval of the exact draft remain part of UC01. The engineer approved the [Stage 3 requirements](model/requirements/UC01_requirements.sysml) on 26 December 2026. A new design can start without an existing model or a protection policy. [Model edit authorization](model/requirements/model_edit_authorisation.sysml) retains the original R-UC01-11 identifier for compatibility with UC03 and existing verification cases.

On 30 November 2026, the engineer confirmed final approval of all twelve Stage 5.2 lifecycle models for UC04 through UC15, as identified in the individual entries below.

- UC01 workflow order (Stage 5.1) approved by the engineer on 30 November 2026. [Workflow](model/behaviour/workflows/UC01/UC01_workflow.sysml)
- UC01 workflow state machine (Stage 5.2), revision `9bc023f`, approved by the engineer on 30 November 2026. Each instance evaluates one invocation through the approved workflow and retains its outcome and evidence. [Lifecycle](model/behaviour/state_machines/UC01_lifecycle.sysml) · [Focused verification](tests/model/verificationcontrols/uc01_test.go)
- Under the engineer’s standing approval for reviewed use-case revisions, the [UC01 Stage 5.1 early simulation workflow](model/behaviour/workflows/UC01/simulations/UC01_early_simulation.sysml) binds an engineer’s on-demand request to the current agreed scenario and attributes start and terminal evidence to that exact run. The reviewed model SHA-256 is `f1ea273ef82ed4e69ba324089af57d614f5ff33bfed2d8d3f96144c8929b0ba9` and the reviewed patch SHA-256 is `8def34d7feb2b582e7b9412a65fb96a6fa08b514870bfa36fd0a0c9ac1566b3e`. The 22 identity controls, 50 other focused controls and recovery passed. All 76 scheduled baseline traces and output values matched. Whole-model validation reported 95,380 self-checks and 1,075 imports with zero findings. The invocation lifecycle, Go binding regeneration, and native execution evidence remain open.

- UC02 approved through Stage 4 by the engineer on 30 November 2026. The engineer approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC02/UC02_workflow.sysml) on 30 November 2026. Revision B received technical clearance for drafting. Rule retries read the current configuration, while save retries reuse the original candidate. Run the [focused call traces](tests/model/verificationcontrols/uc02_test.go) with `go test -count=1 ./tests/model/verificationcontrols -run TestUC02Workflow`.

- Under the engineer’s standing approval for reviewed use-case revisions, the [UC02 Stage 5.1 save workflow](model/behaviour/workflows/UC02/UC02_save.sysml) uses one completed record for storage and the successful reply at model SHA-256 `90a335c0654484918dfb34b0a9bcafd9bb98d5d66de2c2fe5670e99d8e8b6402` and reviewed patch SHA-256 `93fc4ad38a4cf5022a7d9697665b78223581fc114a7fa623f9237815e875c66c`. A confirmed save failure returns the save action’s blocker and retains the original candidate for retry. The three focused evidence controls and the existing workflow and lifecycle traces passed. Whole-model validation reported 93,363 self-checks and 1,065 imports with zero findings. Go regeneration, the correlated Project Records provider and native recovery verification remain open.

- Under the engineer’s standing approval for reviewed use-case revisions, the [typed UC02 Stage 5.1 save workflow](model/behaviour/workflows/UC02/UC02_save.sysml) binds the prepared record to the existing Project Records receipt. The reviewed whole-model SHA-256 is `9ce3879dca1e83ed8c49d1f8359128fbe50c002499b39c3955baca1e6e088ca8` and the reviewed patch SHA-256 is `1227b2a17bd3675cb08a4e310ced78b696979caae1187a05bb2818f522cb5ac8`. Native workflow and lifecycle replays, all 30 modeled UC02 scenarios and four focused typed Go checks passed. Whole-model validation reported 93,522 self-checks and 1,066 imports with zero findings. The generated Go suite needs typed provider wiring for 13 existing verification cases. That fixture migration, concrete callback binding and native persistence verification remain open.

- The engineer approved the UC02 [Stage 5.2 request lifecycle](model/behaviour/state_machines/UC02/UC02_lifecycle.sysml) on 30 November 2026. Revision B received technical clearance for drafting. Each request retains its accepted evidence across retries and refusals. Run its [state-machine traces](tests/model/verificationcontrols/uc02_test.go) with `go test -count=1 ./tests/model/verificationcontrols -run TestUC02Lifecycle`.

- On 5 December 2026, the engineer approved the revised [UC02 Stage 2 use case](model/use_cases/UC02.sysml) at SHA-256 `06cc34eb2d767d2ed9f9020ed2d08c31700ed1f5c783403c86483b15fa68dc9f`. An unorderable prerequisite set produces a blocking gap and closes the request.
- On 5 December 2026, the engineer approved UC02 Stage 3 revision `ebbe7debb787fb8840d1c7a4578bbf07f0ae621f45d80a6f9b77971e77d761c8`. It retires R-UC02-05 and uses R-UC02-01 for blocking gaps. The requirements revision is staged while the downstream references are revised through their approval stages.
- On 5 December 2026, the engineer approved UC02 Stage 4 revision `8ce787fb54814ba1fe6138551928662030070fe6d4b04703d03bb84616639a94`. VC-UC02-05 verifies the blocking gap, closed-ID refusal, and recovery through a fresh request under R-UC02-01.
- On 5 December 2026, the engineer approved UC02 Stage 5.1 revision `2cf41b1aac66c379ef59c7765a0f559c4eca93d4f681627ceb826e24e91c162a`. The workflow reports evidence gaps first and passes a complete prerequisite order to candidate generation.
- On 5 December 2026, the engineer approved UC02 Stage 5.2 revision `d48ecd7acece348e8758f8695b4e2a04e93c346c567452c3ee797fa050cb797d`. The request lifecycle links blocking-gap closure and refusal of a closed request to VC-UC02-05.
- On 5 December 2026, the engineer approved UC02 Stage 6 revision `7a477bb27bbcfb3d8925f079df842ba7138fa1e0a488d3202cb1aa441646e1fa`. The system model removes the satisfaction assertion for the retired R-UC02-05.
- On 5 December 2026, the engineer approved UC02 Stage 7 revision `55c536e9aebb42adeaba1ca02b79ba2a36f7a7c62bbbc5cd785a464bd405396c`. The public `blockingModelGap` reply carries the current request ID and gap details and omits the plan.
- The engineer approved UC02 Stage 8 revision `e68c3748d3b81a6ccd18dd2b2316a2e7f81a884322aaf77b1b72ddc1142e9384`. The three OpenSysML checks passed for shared prerequisites, incomplete ordering, and a dense 18-task graph.
- The engineer approved UC02 Stage 9 revision `1949986a9689108dbc16a8238c804381675ca7cbe08ff810ab9a485e9afa6b2a`. All 278 registered native scenarios and all 59 executable Go verification cases matched the expected results.
- The engineer approved [UC02 Stage 10 scoped validation](docs/stage-10-uc02-validation.md) at SHA-256 `b9333c54a4129876e733eb82fd3456fa51b9e97047a2f00bec1a64361e2a6feb` for draft integration of the ordering and blocking-gap behavior.
- On 6 December 2026, the reviewed UC02 trusted save recovery design was adopted under the engineer’s delegated authority. Stage 5.2 R10 restores the original Planning owner and acknowledged queue for a fenced save. The reviewed model SHA-256 is `b686a963f28999255bf8aec077e26abdbbd4c5a7dde8f198b888ada90da1da26`. [Recovery lifecycle](model/behaviour/state_machines/UC02/UC02_trusted_save_recovery.sysml)
- UC02 Stage 7 R9 binds the original authenticated save, definitive store result and observed caller delivery to the durable owner checkpoint. The reviewed model SHA-256 is `398f04a60752b3b383022466aec8529e9f02cecf13f35cf20c060c7e99dd31e4`. [Interface catalog](docs/interfaces.md#planning-admission-and-save-evidence)
- On 7 December 2026, the reviewed Stage 7 publication update was adopted under the engineer’s delegated authority. Project Records retains independently verified caller delivery before applying committed closure. [Interface catalog](docs/interfaces.md#planning-admission-and-save-evidence)
- The UC02 Stage 9 enrollment covers VC-UC02-15–17 at model SHA-256 `ae5e0e43f7cacefa1707767e1189ec1497065baf7ccac644d34b9cda2dad4fd8`. All 291 native model scenarios matched expectations and all 62 modeled cases passed Go replay. The documented VC-UC03-03 product procedure and the Stage 8 native qualification criteria still apply. [Verification ledger](docs/stage-9-verification.md#uc02-implementation-planning)

- The engineer confirmed UC03 approval through Stage 4 on 30 November 2026. The engineer approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC03/UC03_workflow.sysml) on 30 November 2026. Revision A received technical clearance for drafting. Each invocation evaluates the submitted model and selection and returns either all five memberships or its failure report. Run the [focused traces](tests/model/verificationcontrols/uc03_test.go) with `go test -count=1 ./tests/model/verificationcontrols -run TestUC03Workflow`.

- The engineer approved UC03 Stage 5.2 revision A on 30 November 2026. See the [state report and diagram](docs/diagrams/UC03_lifecycle.md). Each invocation retains the result of one execution of the approved workflow. Run the [lifecycle traces](tests/model/verificationcontrols/uc03_test.go) with `go test -count=1 ./tests/model/verificationcontrols -run TestUC03Lifecycle`.

- The engineer approved UC04 through Stage 4. On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC04_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC04_workflow.md) and [five focused execution traces](tests/model/verificationcontrols/uc04_workflow_test.go). Approval covers the action order only. Repository-wide validation and traceability findings remain under coordinating review.

- On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the modeled [UC04 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC04_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC04_lifecycle.md). The tested lifecycle file has SHA-256 `4a994947016a9717e51fd731ab057f7e5f9f5168250a2dcc729a56b8a0733dca` and MCI 48. The [focused lifecycle driver](tests/model/verificationcontrols/uc04_lifecycle_test.go) exited 0 across six traces, including an empty scaffold, simultaneous read and layout diagnostics, and a corrected submission. At approval, the coordinating chat was running the shared final validator for the repository-wide import audit. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC06 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC06/UC06_workflow.sysml) after reviewing the diagram and focused traces. Approval covers the action order only. The coordinating chat is tracking the outstanding repository-wide validation findings. Selection resolves before evidence collection. Comparison depends on the supplied symptoms and selected evidence, independently of gaps. [Workflow diagram](docs/diagrams/UC06_workflow.md). [Focused traces](tests/model/verificationcontrols/uc06_test.go) cover clarification, partial context and comparison support.

- On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the modeled [UC06 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC06_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC06_lifecycle.md), independently confirming lifecycle MCI 46 and verifying that the [focused lifecycle driver](tests/model/verificationcontrols/uc06_test.go) exited 0. Tested lifecycle file SHA-256 is `9d57fcf75efc853b084a9d95bbf52917912ea4270eb473d66d781e6fa1df1b4a`. The local repository-wide import audit timed out. The coordinating chat is running the shared final validator. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC05 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, Revision B](model/behaviour/workflows/UC05/UC05_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC05_workflow.md) and focused traces. Approval covers the action order only. The coordinating chat is tracking the outstanding repository-wide validation and traceability findings. Technical review cleared branching on the files supported by the request before generation. Check exact returned files, remaining implementation, blocked parts and corrected requests with `go test -count=1 ./tests/model/verificationcontrols -run TestUC05Workflow`.

- On 30 November 2026, under engineer delegation, the coordinating chat approved the modeled [UC05 Stage 5.2 lifecycle, Revision A](model/behaviour/state_machines/UC05_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC05_lifecycle.md), confirming MCI 42 and independently running the [focused lifecycle traces](tests/model/verificationcontrols/uc05_test.go) (exit 0). Tested model SHA-256 `b6efe0a3edaa353723bf971b1405cbb9df4841bb335670efe725ca94c482de25`. The coordinating chat owns the shared final validator and repository-wide import audit. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC11 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved the [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC11/UC11_workflow.sysml), after reviewing the [workflow diagram](docs/diagrams/UC11_workflow.svg) and [focused traces](tests/model/verificationcontrols/uc11_workflow_test.go). Approval covers the action order only. An unresolved path affects both lists. Each resolved path retains its supported actions, with evidence gaps reported separately for update and run. The coordinating chat is tracking the outstanding repository-wide validation findings.

- The engineer approved UC12 through Stage 4. On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC12/UC12_workflow.sysml) after reviewing its [diagram](docs/diagrams/UC12_workflow.md) and focused execution evidence. Approval covers the action order only. Repository-wide validation and traceability findings remain open with the coordinating chat. Technical review cleared request-scoped assessment with a supported path per downstream effect, retained evidence across gaps, and a fresh assessment after clarification. Run the [focused traces](tests/model/uc12open/uc12_test.go) with `go test -count=1 ./tests/model/uc12open -run TestUC12Workflow`.

- On 30 November 2026, the coordinating chat approved the [modeled UC12 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC12/UC12_lifecycle.sysml) under engineer delegation after reviewing the [lifecycle diagram](docs/diagrams/UC12_lifecycle.md), independently checking the lifecycle MCI of 43, and verifying that the [focused lifecycle driver](tests/model/uc12open/uc12_test.go) exited 0. Tested lifecycle SHA-256 `f6c6305946c7efb51d494c40beb2b2d6e2187d7c4f8728c86cd0871bcd21d6fd`. The coordinating chat is running the shared final validator. The repository-wide import audit is pending, and implementation traceability remains open.

- The engineer approved the [UC12 Stage 5.1 R2 change-evidence workflow](model/behaviour/workflows/UC12/UC12_change_evidence.sysml) at model SHA-256 `c842ddf0f6697196df2385ec4c33646e378275d3c0737f2d4ddde47cb723e055` and reviewed patch SHA-256 `c39f30f881194dc2830943b2f3fea007633cec0af98d4b78386f37d6da666345`. The new workflow names unresolved change evidence, withholds disputed relationships and retains independently supported paths. It reuses the existing traversal and preserves the legacy workflow entry. The four focused controls, 11 legacy workflow traces, six legacy lifecycle traces and document queries passed. Whole-model validation evaluated 93,438 self-checks and 1,069 imports with zero findings. Stage 5.2 enriched-result retention and later interface and implementation binding verification remain open.

- The engineer approved the [UC12 Stage 5.2 enriched lifecycle](model/behaviour/state_machines/UC12/UC12_change_evidence_lifecycle.sysml) at model SHA-256 `3a19fbdc72e8d7b2d84a69a68b4f8857924c7746e8e108f9aefa0df081f22b2d` and reviewed patch SHA-256 `9845650ce47e4b6c711ed7316eb212841698356e9ef300455ce45aab30199a0d`. Each invocation retains one exact enriched report before choosing its terminal state. Clarification starts a new invocation. Three enriched cases and six legacy cases passed. Omitting retention left the invocation assessing. Whole-model validation reported 93,868 self-checks and 1,075 imports with zero findings. The Code Evidence architecture binding, interfaces and implementation traceability remain open.

- Under the engineer’s standing approval for reviewed use-case revisions, UC12 Stage 6 records the enriched invocation under [Code Evidence](model/architecture/subsystems/code_evidence.sysml) at model SHA-256 `91d7258cd09b3b9ac7de963aeafe3c6fd5c2cf438fee52b222337599b62298c9` and reviewed patch SHA-256 `516f2668aa3a02a7acb9c4f3de9d3fe4fa70f19de77d529d82ff50b0df354b2c`. The legacy and enriched lifecycles both use the existing workflow port and Operation Gateway boundary. The pinned ownership export and all 23 interface connections passed. Whole-model validation reported 93,910 self-checks and 1,076 imports with zero findings. The typed Stage 7 interface and implementation binding verification are the next gates.

- The engineer approved UC09 through Stage 4. On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved revision A of the [Stage 5.1 workflow order](model/behaviour/workflows/UC09/UC09_workflow.sysml) after reviewing the diagram and focused execution traces. Approval covers the action order only. The [workflow diagram](docs/diagrams/UC09_workflow.md) shows the main and alternate paths. Each invocation resolves its own selection and returns established counterparts, a clarification request, or a trace gap. Run the [focused traces](tests/model/verificationcontrols/uc09_workflow_test.go) to check both directions, stale results and scope indications.

- On 30 November 2026, the coordinating chat, acting under engineer delegation, approved the modeled [UC09 Stage 5.2 lifecycle](model/behaviour/state_machines/UC09_lifecycle.sysml), revision B (file SHA-256 `9c383afb06fe7add74484e4dc65ae2ed77174c12747ebb2f695ca30c5d4a871c`). The coordinator reviewed the [lifecycle diagram](docs/diagrams/UC09_lifecycle.md), confirmed the lifecycle MCI of 47, and independently verified that the [focused lifecycle driver](tests/model/verificationcontrols/uc09_lifecycle_test.go) exited 0. At approval, the repository-wide import audit awaited the coordinator’s shared final validator after a local timeout. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC07 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under the engineer’s delegation, approved the [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC07_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC07_workflow.md) and the [eight passing focused traces](tests/model/verificationcontrols/uc07_test.go). Approval covers the action order only. The coordinating chat is tracking the outstanding repository validation findings.

- On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved the [UC07 Stage 5.2 modeled lifecycle, revision A](model/behaviour/state_machines/UC07_lifecycle.sysml), tested Git blob `8fdddf68fab5fb65589dd22bf337ba82b0b9d976`. The coordinator reviewed the [lifecycle diagram](docs/diagrams/UC07_lifecycle.md), confirmed the lifecycle MCI of 43, and independently verified that the [focused lifecycle driver](tests/model/verificationcontrols/uc07_test.go) exited 0. At approval, the coordinating chat was running the final repository-wide import audit. Implementation traceability remained open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC14 through Stage 4 on 30 November 2026. On the same date, the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC14_workflow.md) and seven passing focused traces and approved the [Stage 5.1 workflow order](model/behaviour/workflows/UC14/UC14_workflow.sysml), revision B. Approval covers action order only. The coordinating chat is tracking the repository-wide findings recorded at handoff (UC08 validation and satisfaction links, and open implementation traceability). Technical review cleared fresh evidence requests after clarification and validation of each exact draft after correction. Run the [focused traces](tests/model/uc14open/uc14_test.go) with `go test -count=1 ./tests/model/uc14open -run TestUC14Workflow`.

- Under engineer delegation, the coordinating chat approved the [UC14 Stage 5.2 lifecycle](model/behaviour/state_machines/UC14_lifecycle.sysml), revision B, on 30 November 2026 after reviewing the [lifecycle diagram](docs/diagrams/UC14_lifecycle.md) and independently confirming MCI 43 and [seven passing lifecycle traces](tests/model/uc14open/uc14_test.go). Tested lifecycle file SHA-256 `249ea869aac995218969795f78cde4a9db14e5284152d754c6ca51791d51c6ea`. The coordinating chat owns the final repository-wide import audit. The traceability audit linked all 57 requirements to design and verification. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC13 through Stage 4 and approved the Stage 5.1 workflow order, revision B, on 30 November 2026. For each submitted change intent and repository state, Syseng identifies definitions requiring edits, distinguishes same-name definitions, and excludes affected elements that need no edit. Before the agent opens source, Syseng returns either the complete target set or an incomplete result identifying specific unresolved gaps. Each exact target returned includes its qualified name, definition location in the submitted state, and relevance. Either reply ends the invocation. The agent may follow the returned locations after a complete reply or clarify an incomplete request and resubmit for a fresh evaluation. On 30 November 2026 the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC13_workflow.svg) and focused execution evidence and approved revision B’s action order only. [Use case](model/use_cases/UC13.sysml) · [Requirements](model/requirements/UC13_requirements.sysml) · [Verification cases](model/verification/UC13_verification.sysml) · [Revision B workflow](model/behaviour/workflows/UC13/UC13_workflow.sysml) The coordinating chat approved the Stage 5.2 lifecycle plan A for modeling. The [modeled lifecycle](model/behaviour/state_machines/UC13_lifecycle.sysml), [diagram](docs/diagrams/UC13_lifecycle.svg) and [focused traces](tests/model/verificationcontrols/uc13_lifecycle_test.go) await final approval.

- The engineer approved UC10 through Stage 4. On 30 November 2026, the coordinating chat exercised the engineer’s delegated authority and approved [Stage 5.1 workflow order, revision B](model/behaviour/workflows/UC10/UC10_workflow.sysml) after reviewing the [workflow diagram](docs/diagrams/UC10_workflow.md) and [14 passing focused traces](tests/model/verificationcontrols/uc10_test.go). Approval covers the action order only. At handoff, whole-model validation reported five documentation violations and five unevaluated connector checks in UC08. The traceability audit reported seven missing satisfaction links across UC08 and UC15 and an open implementation-traceability finding. The coordinating chat is tracking repository-wide checks.

- On 30 November 2026, the coordinating chat approved the modeled [UC10 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC10_lifecycle.sysml) under the engineer’s delegation after reviewing the [lifecycle diagram](docs/diagrams/UC10_lifecycle.md), independently confirming lifecycle MCI 45 and running the [focused traces](tests/model/verificationcontrols/uc10_lifecycle_test.go) with exit 0. Tested lifecycle file SHA-256 `e2992b9f071a52e33f361702cb583f709f3e0a50f6d618f3528db34f9a9a6e10`. The coordinating chat is tracking the repository-wide import audit in its shared final validator. The traceability audit found all 57 requirements linked to design and verification. Implementation traceability remains open pending implementation sources and an approved action-to-function binding format.

- The engineer approved UC15 through Stage 4 and approved the conceptual Stage 5.1 workflow order, revision B, on 30 November 2026. Under the engineer’s delegation, the coordinating chat reviewed the [workflow diagram](docs/diagrams/UC15_workflow.md) and [focused traces](tests/model/uc15open/uc15_test.go) and approved the [encoded Stage 5.1 action order, revision B](model/behaviour/workflows/UC15/UC15_workflow.sysml). Syseng assesses each attempt and retry using its actual route and current conditions. A missing prerequisite or a bypass ends the attempt before any effect and produces an attempt-specific blocker report. Each effect requires a pass that still applies to that attempt, operation, route, approved workflow and governing step. Independent edit rules remain binding. [Requirements](model/requirements/UC15_requirements.sysml) · [Verification cases](model/verification/UC15_verification.sysml)

- Under engineer delegation, the coordinating chat approved UC15 Stage 5.2 lifecycle plan B for modeling. The coordinating chat reviewed the [lifecycle diagram](docs/diagrams/UC15_lifecycle.md), independently checked the state-machine MCI and [focused lifecycle traces](tests/model/uc15open/uc15_test.go), and approved the [modeled Stage 5.2 lifecycle, revision B](model/behaviour/state_machines/UC15/UC15_lifecycle.sysml). [Tested UC15 workflow, lifecycle, drivers and diagram snapshot](https://github.com/rabii-chaarani/syseng/tree/020292069b7ae2d5266996712d6e9d203c2255ec) SHA-256: `0e9bd4222200c034317d567befdb3e81746c30a61579b59e256f55c2a29631c7`. The coordinating chat owns the final repository-wide import audit. Implementation traceability remains open. The engineer approved a narrow Stage 5.1 encoding correction to retain repeated effect outcomes in order. The [focused lifecycle traces](tests/model/uc15open/uc15_test.go) cover terminal capture and repeated outcomes.

- The engineer approved UC08 through Stage 4. On 30 November 2026 the coordinating chat, acting under engineer delegation, reviewed the [workflow diagram](docs/diagrams/UC08_workflow.md) and [ten passing focused traces](tests/model/verificationcontrols/uc08_test.go) and approved the [Stage 5.1 workflow order, revision A](model/behaviour/workflows/UC08/UC08_workflow.sysml). Approval covers action order only. All three UC08 requirements have design and verification links. The repository-wide audit remains open on implementation traceability.

- On 30 November 2026, the coordinating chat, acting under the engineer’s delegation, approved the modeled UC11 Stage 5.2 lifecycle revision B after reviewing the [lifecycle diagram](docs/diagrams/UC11_lifecycle.svg) and independently confirming the MCI scores and the [focused lifecycle driver](tests/model/verificationcontrols/uc11_lifecycle_test.go) exit status of 0. The tested [state machine](model/behaviour/state_machines/UC11/UC11_lifecycle.sysml) has MCI 48 (SHA-256 prefix `20a7c97adbb0`), and its [retained reply definition](model/behaviour/state_machines/UC11/UC11_reply.sysml) has MCI 36 (`bbba2904ec07`). Each submission runs the approved workflow once and retains its reply before classifying the independent update and run completeness flags. At approval, the repository-wide import audit remained unverified after the API-JSON export timeout. Implementation traceability remained open because `src/` had no implementation sources and the model had no approved action-to-function binding format. The coordinating chat owns the shared final validator run.

- On 30 November 2026 the coordinating chat, acting under engineer delegation, approved the modeled [UC08 Stage 5.2 lifecycle, revision A](model/behaviour/state_machines/UC08_lifecycle.sysml) after reviewing the [lifecycle diagram](docs/diagrams/UC08_lifecycle.md) and independently running the [focused lifecycle traces](tests/model/verificationcontrols/uc08_lifecycle_test.go). Tested state-machine SHA-256 `d44d57f8e6d698e6a4b1cd942eea31edcf66f96354c407188251078b082f0e48`, MCI 43. Eight instances and a missing-record fault injection passed. The coordinating chat is tracking the shared final import audit. The repository-wide traceability audit exited 1 on implementation traceability; all 57 requirements have design and verification links.

- On 4 December 2026 (Australia/Darwin), the engineer approved the exact [UC08 Stage 5.1 launch-order amendment](model/behaviour/workflows/UC08/UC08_workflow.sysml) (patch SHA-256 `cb29394acd0679c910fab631c794009e184707f36f763536c666f6d05a8ecbf0`). The four preflight checks remain in order. A reason-only reply requires a refused launch or confirmation that execution never began. A confirmed start returns an observation record, including an empty record if execution stops before the first observation. The existing Stage 5.2 lifecycle already distinguishes these replies. Updating the malformed-reply test expectation requires separate verification approval.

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
| [Artifact Generation](model/architecture/subsystems/artifact_generation.sysml) | UC03 component structure, UC04 repository scaffold, UC05 source generation · [Read-only setup](docs/artifact-setup.md) |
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
roles. Both builds use MCP Go SDK v1.9.1, `modernc.org/sqlite` v1.63.0 and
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

### UC08 native execution deployment

The engineer approved the UC08 deployment sequence on 7 December 2026.
ModelAdapter owns a private scenario execution provider on Darwin arm64 and
Windows amd64. The existing OpenSysML CLI retains model loading, validation,
and semantic queries. The Operation Gateway authorizes the exact prepared
effect and ModelAdapter consumes the preparation atomically before launch.
An exact retry can recover prior evidence without launching again.

Independent review covered revision B, patch SHA-256
`10b880b39afad23d44d444d2359b04b9b73e192fe470073b4a587bc46567dec5`.
The model snapshot SHA-256 was
`cfdc9eed2ac5e0675f392f408c10dee5feb3d187e85ff407c930d270bb2df060`.
Whole-model validation, including 1,119 imports, and the document queries
passed. The engineer approved advancing while the confirmed baseline
implementation-binding findings remain open. Final traceability still requires
exit 0. Exact native provider and governing broker qualification remain open.
[Deployment](model/architecture/desktop_deployment.sysml) ·
[ModelAdapter ownership](model/architecture/subsystems/project_services.sysml)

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
[checker](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_interface_contracts.py) together by path.

Run the current topology, catalog and interface fixture checks from the repository root.

```sh
go test -count=1 ./tests/model/interfaceaudit
go test -count=1 ./tests/model/verificationcontrols -run '^(TestInterfaceBoundaries|TestPlanningInterfaceProjection)$'
```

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

The engineer approved UC07 Stage 7 R2 at whole-model SHA-256
`cd9deb11bbb2a201df8bb1b9d9477dd0888d71d861070f9cedd89b4f5971fd8f` and
reviewed interface patch SHA-256
`d01566ae63652a3bd66eeded43743f9693169775ea7d3bfb3cf879db19cdc21c`.
The amendment binds design-review evidence to the engineer's invocation and
selected model entry. It distinguishes an observed model read failure from an
execution error and establishes the source of optional review expectations.
[UC07 review evidence contracts](docs/interfaces.md#standalone-design-review-evidence)

OpenSysML evaluated 93,326 self-checks with zero violations or unevaluated
checks. The whole-model import audit covered 1,065 imports with zero duplicate
or unused imports. All 228 model files scored below 50 with MCI extension
0.63.0. The document queries and interface checks passed, and all 57
requirements retain design and verification links. Go regeneration and native
provider qualification remain open.

The engineer approved the UC08 Stage 7 scenario evidence amendment at
whole-model SHA-256
`ff31d006b9810e9b5aa45a236aae949e5383c612ecc995c7912780e1029be7c8`
and reviewed interface patch SHA-256
`95ea4e2c8fb32c069a87f0d0592a07716f52145b1d8290d0213d643550266ef2`.
The gateway binds the authenticated scenario selection, exact ordered inputs
and a one-use preparation to the authorized execution. The provider reports
verified launch and terminal evidence for that invocation.
[Stage 7 interface catalog](docs/interfaces.md)

OpenSysML evaluated 93,546 self-checks with zero violations or unevaluated
checks. The import audit covered 1,066 imports with zero duplicate or unused
imports. Document queries, interface checks and four typed evidence controls
passed. All 57 requirements retain their design and verification links. The
verification controls for launch refusal and malformed results, regenerated Go
bindings and native runner qualification remain open.

Under the engineer’s standing approval for reviewed use-case revisions, UC09 Stage 7 R3 defines typed endpoint and correspondence evidence on the existing ports. Initial resolver responses establish canonical model and repository scopes. Later evidence checks match the established scopes, operation, response type and observed graph generation. The reviewed whole-model SHA-256 is `5c4965c3120fe772f253d7c8d9549881dc85734c3eec36acb4a30c81ba901bc5` and the reviewed patch SHA-256 is `69714b09e9da2c3543b667430ab00540b5a1c442910f75addf1f282f56fb2db6`. All 104 native controls passed. Whole-model validation reported 96,298 self-checks and 1,118 imports with zero findings. Scratch Go regeneration passed 59 of 60 modeled cases. Concrete provider binding and native verification remain open.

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

### UC08 private native execution interface

The engineer delegated model decisions for the UC08 implementation. Revision F
defines the private, one-run native session used by ModelAdapter, including
exact source and input binding, evidence correlation, cooperative cancellation,
and terminal closure. The original public scenario operation continues to use
the existing ModelEvidencePort and approved workflow. A scoped typed entry-read
failure ends preflight. An authority, correlation, or provider failure follows
the execution-error path.

Independent review covered revision F at patch SHA-256
`58814631bec81412e5d2b42186d2b077b75043d720065f912bb2d38eedc9197e`,
model snapshot SHA-256
`76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63`.
Pinned native structural validation and the required queries passed. The
provider's standalone native controls passed on Darwin arm64 and Windows amd64.
Exact integrated device policy, the qualified worker factory, Windows broker
execution, and final whole-model traceability remain qualification gates.
[Private native session](docs/interfaces.md#private-native-scenario-session) ·
[Windows standalone evidence](https://github.com/rabii-chaarani/syseng/actions/runs/47721348264)

## Stage 8 focused analysis

On 1 December 2026 the engineer approved revision A at the snapshot below. The
[analysis case](model/analysis/desktop_qualification.sysml) evaluates one
native configuration at a time. The
[evidence matrix](docs/stage-8-qualification.md) records the required
observations, existing model and prototype evidence, and draft verification.
Native qualification is pending on both approved targets.

Review snapshot `08c54f099bb9d13c750536ceac3ba8a8dadbf3218967c18cc0c151ea21c041b9`
uses the Stage 6 digest algorithm over the [analysis case](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/model/analysis/desktop_qualification.sysml), [evidence matrix](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/docs/stage-8-qualification.md), and
[original focused checker](https://github.com/rabii-chaarani/syseng/blob/020292069b7ae2d5266996712d6e9d203c2255ec/tests/model/check_desktop_qualification.py) in path order.
Run the current qualification, item typing, verdict and ledger link checks with
`go test -count=1 ./tests/model/verificationcontrols`. Set `SYSML` to override the OpenSysML executable for this package.

## Stage 9 verification cases

See the [Go replay commands](planning/python-test-migration.md#replay-commands-for-historical-verification-procedures) for driver names in the approved procedures.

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
