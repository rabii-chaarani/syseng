# Syseng Stage 7 interface contracts

Revision A is the interface draft for UC01–UC15. The engineer workflows and
review decisions use separate, authenticated logical channels over the same
protected local broker endpoint. The engineer workflow channel serves
the graphical workspace, UC01 early simulation, UC02 and UC06–UC10 calls. UC15 evaluates independently
observed agent attempts.

## Workflow operations

The request and reply columns name the model payloads. Each MCP tool has its
own named input and output schema. The CLI renders the corresponding typed
reply. The operation names are the candidate wire mapping for this draft.

| Use case | Channel | Operation | Request item | Reply item | Requirements and verification |
|---|---|---|---|---|---|
| UC01 | GUI | `readWorkspace` | `SysengWorkspaceInterface::ReadWorkspace` | `SysengWorkspaceInterface::WorkspaceStatus` | [R-UC01-04–10](../model/requirements/UC01_requirements.sysml) · [VC-UC01-04–10](../model/verification/UC01_verification.sysml) |
| UC14 | GUI | `startExamination` | `SysengWorkspaceInterface::StartExamination` | `SysengWorkspaceInterface::WorkspaceStatus` | [R-UC14-01–04](../model/requirements/UC14_requirements.sysml) · [VC-UC14-01–04](../model/verification/UC14_verification.sysml) |
| UC14 | GUI | `readExamination` | `SysengWorkspaceInterface::ReadExamination` | `SysengWorkspaceInterface::WorkspaceStatus` | [R-UC14-01–04](../model/requirements/UC14_requirements.sysml) · [VC-UC14-01–04](../model/verification/UC14_verification.sysml) |
| UC09 | GUI | `traceModel` | `SysengWorkspaceInterface::TraceModel` | `SysengWorkspaceInterface::ModelTrace` | [R-UC09-01–02](../model/requirements/UC09_requirements.sysml) · [VC-UC09-01–02](../model/verification/UC09_verification.sysml) |
| UC01 | MCP | `syseng_design` | `SysengUC01Interface::DesignCall` | `SysengUC01Interface::DesignReply` | [R-UC01-01–11](../model/requirements/UC01_requirements.sysml) · [VC-UC01-01–11, E2E](../model/verification/UC01_verification.sysml) |
| UC01 | CLI | `syseng simulate-early` | `SysengUC01EarlySimulationInterface::RequestEarlySimulation` | `SysengUC01EarlySimulationInterface::EarlySimulationReply` | [R-UC01-09](../model/requirements/UC01_requirements.sysml#L152) · [VC-UC01-09](../model/verification/UC01_verification.sysml#L251) |
| UC02 | MCP and CLI | `syseng_plan_start` and `syseng plan start` | `SysengUC02Interface::StartPlanning` | `SysengUC02Interface::PlanningReply` | [R-UC02-01–04, 06–11](../model/requirements/UC02_requirements.sysml) · [VC-UC02-01–11, 13–14](../model/verification/UC02_verification.sysml) |
| UC02 | MCP and CLI | `syseng_plan_continue` and `syseng plan continue` | `SysengUC02Interface::ContinuePlanning` | `SysengUC02Interface::PlanningReply` | [R-UC02-01–04, 10–11](../model/requirements/UC02_requirements.sysml) · [VC-UC02-02–05, 10–11, 13–14](../model/verification/UC02_verification.sysml) |
| UC02 | CLI | `syseng plan rules` | `SysengUC02Interface::ConfigurePlanningRules` | `SysengUC02Interface::PlanningRuleReply` | [R-UC02-01, 04](../model/requirements/UC02_requirements.sysml) · [VC-UC02-04, 13](../model/verification/UC02_verification.sysml) |
| UC03 | MCP | `syseng_component_structure` | `SysengArtifactInterfaces::GenerateComponentStructure` | `SysengArtifactInterfaces::ComponentStructureReply` | [R-UC03-01–04](../model/requirements/UC03_requirements.sysml) · [VC-UC03-01–04](../model/verification/UC03_verification.sysml) |
| UC04 | MCP | `syseng_repository_scaffold` | `SysengArtifactInterfaces::GenerateScaffold` | `SysengArtifactInterfaces::ScaffoldReply` | [R-UC04-01–02](../model/requirements/UC04_requirements.sysml) · [VC-UC04-01–02](../model/verification/UC04_verification.sysml) |
| UC05 | MCP | `syseng_generate_source` | `SysengArtifactInterfaces::GenerateSource` | `SysengArtifactInterfaces::SourceGenerationReply` | [R-UC05-01–03](../model/requirements/UC05_requirements.sysml) · [VC-UC05-01–03](../model/verification/UC05_verification.sysml) |
| UC06 | CLI | `syseng investigate` | `SysengEngineerReviewInterfaces::InvestigateFeature` | `SysengEngineerReviewInterfaces::InvestigationReply` | [R-UC06-01–02](../model/requirements/UC06_requirements.sysml) · [VC-UC06-01–02](../model/verification/UC06_verification.sysml) |
| UC07 | CLI | `syseng review-design` | `SysengEngineerReviewInterfaces::ReviewDesign` | `SysengEngineerReviewInterfaces::DesignReviewReply` | [R-UC07-01–02](../model/requirements/UC07_requirements.sysml) · [VC-UC07-01–02](../model/verification/UC07_verification.sysml) |
| UC08 | CLI | `syseng exercise` | `SysengEngineerReviewInterfaces::ExerciseScenario` | `SysengEngineerReviewInterfaces::ScenarioExerciseReply` | [R-UC08-01–03](../model/requirements/UC08_requirements.sysml) · [VC-UC08-01–03](../model/verification/UC08_verification.sysml) |
| UC09 | CLI / GUI | `syseng trace` | `SysengEngineerTraceInterfaces::TraceCorrespondences` | `SysengEngineerTraceInterfaces::CorrespondenceReply` | [R-UC09-01–02](../model/requirements/UC09_requirements.sysml) · [VC-UC09-01–02](../model/verification/UC09_verification.sysml) |
| UC10 | CLI | `syseng verify` | `SysengEngineerTraceInterfaces::VerifyLinkedBehaviour` | `SysengEngineerTraceInterfaces::LinkedVerificationReply` | [R-UC10-01–03](../model/requirements/UC10_requirements.sysml) · [VC-UC10-01–03](../model/verification/UC10_verification.sysml) |
| UC11 | MCP | `syseng_select_tests` | `SysengChangeInterfaces::SelectTests` | `SysengChangeInterfaces::TestSelectionReply` | [R-UC11-01–02](../model/requirements/UC11_requirements.sysml) · [VC-UC11-01–02](../model/verification/UC11_verification.sysml) |
| UC12 | MCP | `syseng_assess_impact` | `SysengChangeInterfaces::AssessChangeImpact` | `SysengChangeInterfaces::ChangeImpactReply` | [R-UC12-01–02](../model/requirements/UC12_requirements.sysml) · [VC-UC12-01–02](../model/verification/UC12_verification.sysml) |
| UC12 | MCP | `syseng_assess_impact_with_evidence` | `SysengUC12Interface::AssessChangeImpactWithEvidenceCall` | `SysengUC12Interface::ChangeImpactEvidenceReply` | [R-UC12-01–02](../model/requirements/UC12_requirements.sysml) · [VC-UC12-01–02](../model/verification/UC12_verification.sysml) |
| UC13 | MCP | `syseng_locate_edit_targets` | `SysengChangeInterfaces::LocateEditTargets` | `SysengChangeInterfaces::EditLocationReply` | [R-UC13-01–02](../model/requirements/UC13_requirements.sysml) · [VC-UC13-01–02](../model/verification/UC13_verification.sysml) |
| UC14 | MCP | `syseng_examine_codebase` | `SysengUC14Interface::ExamineCodebase` | `SysengUC14Interface::ExaminationReply` | [R-UC14-01–03](../model/requirements/UC14_requirements.sysml) · [VC-UC14-01–03](../model/verification/UC14_verification.sysml) |
| UC14 | MCP | `syseng_validate_drafts` | `SysengUC14Interface::ValidateDrafts` | `SysengUC14Interface::DraftValidationReply` | [R-UC14-04](../model/requirements/UC14_requirements.sysml) · [VC-UC14-04](../model/verification/UC14_verification.sysml) |

Expose the selected request item's fields, including inherited fields, as
JSON object properties using their SysML names. A singular member with
multiplicity one is required. An absent optional member is omitted. Collections
are arrays, including established empty collections. Preserve model order and
repetitions where the model defines them.

On MCP, return the typed object as `structuredContent` and its serialized JSON
as a text content block. Use JSON-RPC errors for protocol failures such as
malformed call messages and unknown tools. Input validation and tool execution
failures use a tool error result. A valid modeled blocker, partial result, or
inconclusive verdict carries its defined reply and diagnostics.
[MCP tools specification](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

The macOS arm64 UC05 Go launch uses `syseng host -config <absolute JSON>` as
the Codex stdio command. Its trusted deployment configuration supplies the
enrolled caller and profile, registered Git snapshots, provider tool paths,
SQLite policy store, and invocation timeout. The `Enabled` field defaults to
false. When enabled, the host supervises separate broker and SDK adapter
processes and uses both protected channels for each source request. The
native acceptance fixture checks discovery, exact Go bytes, compiled behavior,
and policy across launches.
[Native acceptance fixture](../tests/Syseng/nativeGo/verify_native_go.py)

## Distinctions that affect a call

- **UC01.** Design Control builds the workflow request from authoring input and
  retained records. Validation outcomes and human decisions are recorded by
  their respective authorities. A proposed edit or simulation is evaluated
  under the current workflow and the approved authorization rules.
- **UC02.** A start supplies the model revision and selected scenarios. A
  continuation supplies the request ID and any corrections. The broker binds
  each call to the authenticated project and original caller, and uses the
  stored request state to select the continuation. Refused calls preserve the
  accepted record. Rule retries read current rules and save retries use the
  retained candidate. A successful save commits the exact plan and request
  before the reply, then the request closes. The public reply excludes pending
  state and the private candidate on a failed save. When a valid prerequisite
  order or a task outcome cannot be determined, the broker returns
  `blockingModelGap` with the current request ID and gap details, closes the
  request, and omits the plan. An unavailable revision also closes the request.
  Unresolved selections, missing or unresolved rules, and a failed save have
  their own replies and leave the request open.
- **UC03–UC05.** Component structure returns all five categories or a failure.
  A scaffold may be valid and empty. Source generation returns supported files
  and remaining implementation, including partial results and blockers.
  Generated files carry the exact text for the paths reported by the workflow.
- **UC06–UC10.** Retain available investigation or review material alongside
  gaps. A scenario interrupted after start retains its observations and
  reason. Tracing can return counterparts, clarification, or missing links.
  Linked verification returns the model revision and actual tested build with
  a conclusive result. An inconclusive reply carries its cause and available
  observations. The broker retains the runner's recorded build when available.
- **UC11–UC13.** Test update and run selections each carry their own gaps.
  Impact results retain established paths when other evidence is missing.
  Exact edit targets identify qualified names, locations, and reasons even
  when other roles remain unresolved.
- **UC14.** Examination binds an ID to broker-owned evidence for the originating
  caller, project, version, and scope. Draft validation is a fresh invocation
  with the matching examination and an ordered list of exact submissions.
  Checks run against each submission and retain repeated receipts. A missing
  or mismatched examination yields clarification before any validation result
  is released.

## Standalone UC01 design in Codex on macOS

The trusted pilot enables `SYSENG_ENABLE_NATIVE_DESIGN` and
`SYSENG_ENABLE_STANDALONE_DESIGN` together. Standalone mode defaults off
and cannot run alongside governed draft mode. The agent calls
`syseng_design` with the problem and accumulated interview answers.
Repeat the same completed interview without a draft to retrieve its current
status. The authenticated project and caller scope the stored transcript.
A different opening transcript selects a different design.

A submission adds `draft.stageName`, `draft.baseRevision` and ordered
`draft.files` with relative SysML paths and contents. Use `new` for the first
revision, then the returned revision ID. Approved input files remain
immutable. The broker validates the exact candidate together with prior
approved files in an isolated workspace. No working model is opened.

The optional `standalone` reply contains the design ID, revision, stage,
fingerprint, status, next stage and findings. Status values are `ready`,
`validating`, `failed`, `pending`, `withheld` and `approved`. An identical
retry reads the current status. Use `validate:<revision>` and the same files
to start a fresh attempt after interrupted validation. The five ordinary stages end with Completed verification cases.
The last two require cycle and required API checks. If a reviewer cancels, request a fresh
presentation with the exact same draft and `review:<revision>` only at
the engineer's request. This invalidates the earlier offer. Approval or
withholding requires a separate authenticated human decision. A stale
decision cannot change a newer revision. The pilot does not declare final
system validation from a stage approval.

### Standalone scenario agreement

After the last ordinary approval, the [protected exchange](../model/architecture/interfaces/UC01_standalone_review.sysml)
binds the authenticated reviewer to the selected design, approved assembly,
scenario, inputs, expected behaviour and executable closure. Read back an
uncertain disposition before retrying. Declining or correcting terms leaves
the stage approvals intact. A changed assembly or terms needs fresh agreement.
The [selection guard](../model/behaviour/workflows/UC01/UC01_standalone_agreement.sysml)
requires agreement on every selected scenario before final validation. A
status-only agent call cannot select, agree, execute or confirm final approval.

On the macOS pilot, run `syseng review-standalone` from the enrolled engineer
session. The signed build pins the enrollment and qualification files with
`main.examinationPath`, `main.examinationDigest`, `main.qualificationPath` and
`main.qualificationDigest`. Use the same opt-in settings as the installed Codex
profile, including its native examination and macOS worker flags. This command
takes no arguments. The qualification file lists the exact ordered artifact
paths, digests and model parts, the trace queries and their reviewed result,
and the scenario schedules with explicit inputs and independent expected
outputs. This pilot uses the last approved source as the simulation driver.

The engineer selects the presented scenario set as a unit. The reviewer
displays the exact sources and terms before local authentication. After
agreement, the broker checks the immutable assembly and records the observed
outputs before presenting the final offer. The final window requires separate
confirmation of architecture review, expected behaviour and simplicity.
Closing it leaves the saved offer available. Running the command again with
the same qualification rechecks the offer without rerunning those simulations.
A changed qualification requires fresh agreement. A status-only Codex call
returns `complete` only after the final decision is durably recorded.

## Graphical workspace

The same SolidJS and SUID build runs on Linux, Windows and macOS.
The Go workspace process serves packaged files on loopback. Bind each
browser session to one project and restrict requests to the local origin.
Pairing identifies the session. Only the authenticated engineer channel
can authorise a change to settings or a human decision on an exact offer.
Reject stale and foreign requests before any effect.

The [workspace contract](../model/architecture/interfaces/workspace.sysml)
uses the authenticated engineer workflow channel for scoped examination,
status and trace queries. Only the agent host starts UC01 through
`syseng_design` on the MCP server. The GUI visualises an existing model
in Architecture and Behaviour. Every relationship can be followed from
either endpoint within the selected revision. Design Control owns the design ID. Code Evidence
examines a pinned scope read-only. The model retains supplied intent separately
from observations. A status reply distinguishes model findings from source
citations and gaps. A model trace returns ordered elements
and observations. Use the UC09 correspondence call for action and function
navigation. Identify absent implementation, stale evidence and missing
links separately.

For UC14, `StartExamination` records the enrolled source revision, scope
and supplied intent. The workspace shows the exact MCP request for that
selection. The engineer passes it to the enrolled agent host. An authorised
`syseng_examine_codebase` call matching the agent, project, revision and
scope links the retained examination. `ReadExamination` returns the
selection and current citations and gaps to the initiating engineer.
Only the original agent can submit the resulting drafts for validation.
Acceptance of examination evidence leaves design validation outstanding.

For an MCP design, `ReadWorkspace` accepts only the design ID. The launcher
binds it to an enrolled project, profile and author and authenticates the
engineer. Project Records reads the approved inputs and current revision
together. Model Adapter resolves that immutable selection outside the read
transaction. Before returning `WorkspaceStatus`, the gateway checks that
the enrollment and snapshot still match. The optional `modelApiJson` field
contains the OpenSysML viewer projection for the returned revision. Clear
the previous diagram if a refresh fails or returns no projection. Show
available findings even when no diagram can be built. Viewing never creates
a review offer, records a decision or invokes an agent operation.

Only the protected review channel accepts `ReadApprovalPoints` and
`ReplaceApprovalPoints`. A successful settings reply carries
`ReviewReceipt.settings`. Other replies omit it. A new project uses human
approval everywhere. Autonomous mode selects Needs and Use cases. Custom
mode requires a list of point names, including an explicit empty list for
no approvals. Scenario agreement and Final validation are separate points.
Reject missing or invalid selections, repeats, foreign callers and obsolete
revisions without changing the policy. Recheck the current selection
before settlement, retire old offers and reopen affected automatic decisions.
No selection disables validation or simulation.

### Workspace usability checks

Use the same tasks on both starts. These checks apply the
[GUI design principles in LogRocket](https://blog.logrocket.com/ux-design/essential-gui-design-principles/)
to the workspace.

| Task | Expected observation |
|---|---|
| Switch between a new design and a codebase | Navigation, search, approval settings and step labels retain their positions and meanings. The workspace opens the existing design and never offers a UC01 start action. |
| Find a step and inspect its evidence | Map and list identify the same selected step and revision. Details open on demand. Dismissing them returns focus to the step. |
| Select architecture only, then clear all points | The summary names the selected point or explicitly says that no approvals are required. Saving shows progress and the confirmed selection. A failed save preserves the previous settings and explains how to retry. |
| Inspect a blocked simulation | The status names the affected step, distinguishes expected and observed results and gives a recovery action. The reason stays visible without hover or colour cues. |
| Complete these tasks without a pointer | All controls have names, visible focus and a predictable tab order. A keyboard user can inspect every step and escape panels. Status changes are announced by assistive technology. |
| Inspect the dark workspace at normal and enlarged text sizes | Body text starts at 16 px or the platform equivalent. Text and controls remain legible without clipping. Measure contrast against the actual backgrounds, including translucent selections and focus indicators, and check WCAG AA contrast. |

For validation with engineers, observe these tasks without prompting.
Record where participants hesitate, lose their place, misunderstand who
will decide, or cannot recover. Retest the affected task after a correction.
Report participant observations separately from automated checks.

## Engineer review and protected attempt reporting

The `EngineerReviewPort` carries `syseng review offer`,
`syseng review decide`, and `syseng review reopen`. Their requests are
`ReadReviewOffer`, `DecideReviewOffer`, and `ReopenApprovedStage`. All three
return `ReviewReceipt` from `SysengUC01ReviewInterface`. The current offer
binds the offer ID and draft ID to the exact fingerprint and validated input
revisions. Design Control binds the reviewer from the authenticated review
channel. A stale offer or decision leaves the accepted approval record in
place. [R-UC01-05–08](../model/requirements/UC01_requirements.sysml) ·
[VC-UC01-05–08](../model/verification/UC01_verification.sysml)

For [final validation](../model/behaviour/workflows/UC01/UC01_completion.sysml),
Design Control selects the final stage from the accepted schedule. A protected
read reserves a fresh validation attempt separately from ordinary registration.
The receipt presents only `finalOffer` with its exact assembly, source revisions,
checks, traces and simulation observations. The offer and draft IDs bind this
immutable presentation to one project and authenticated engineer across
restart. The owner retains the corresponding stage approvals. Agent replies
omit `finalEvidence` and convey only status and a safe reason for this route.

An ordinary `withhold` can include `feedbackKind`. On the protected CLI
use `--feedback-kind` with `clearCorrection`, `unresolvedDecision` or
`affectsEarlierApproval`. Only the last kind requires `--earlier-offer-id`
(`earlierOfferId` on the wire). The reply identifies the current
`earlierRevision` for a separate authenticated reopening. Unresolved
feedback blocks replacement until clarification on the same offer.
Clear feedback returns `retry` for a revised submission. Omit scenario
decisions and final confirmations when sending feedback.

Final approval requires `finalConfirmation` with `architectureReviewed`,
`expectedBehaviourConfirmed` and `simplicityConfirmed` explicitly true.
On the engineer CLI, supply all three values using
`--architecture-reviewed=true`, `--expected-behaviour-confirmed=true` and
`--simplicity-confirmed=true`. An explicit false blocks approval.
Withholding carries no confirmation. Neither permits a scenario decision.
Ordinary review rejects final fields. Missing, false, mixed, stale or foreign
decisions and conflicting retries are rejected without advancing the checkpoint.
A protected read of stale evidence cannot authorize a decision.

Before settlement, recheck the ledger, approved sources and exact evidence
inside the owner and Records transaction. Persist the decision, receipt and
checkpoint atomically. Approval reports completion. Withholding records the
decision without completion. After a lost response, the exact authenticated
retry returns the durable disposition and reason without reapplying it.
An unresolved write blocks another decision until reconciliation. Preserve the
last established checkpoint. [VC-UC01-10 and VC-UC01-E2E](../model/verification/UC01_verification.sysml)

A protected offer can include `proposedScenario` after ModelAdapter has
verified its qualified scenario, exact revision, immutable base, overlay and
complete executable dependency closure, bound inputs, and independently
specified expected behaviour. The existing `decide` request can include
`scenarioDecision` with `agreed` and `reviewedTerms` from that offer.
Design Control compares the echoed terms with the current protected offer and
takes the reviewer and project from the authenticated channel. An omitted or
declined scenario decision, or a well-formed mismatch, supplies no agreement
and leaves ordinary voting semantics in place. The optional `scenarioOutcome`
reports the agreement disposition on the protected channel. Agent design
replies carry no proposal, scenario decision or agreement evidence.
[R-UC01-06, 09](../model/requirements/UC01_requirements.sysml) ·
[VC-UC01-06, 09](../model/verification/UC01_verification.sysml)

For this preflight the gateway adds the optional `scenarioClosure` member
to the protected draft's existing ModelEvidence `validate` exchange. It
observes the Design Control connection and protected review route before
forwarding. ModelAdapter independently checks the actual scoped base, exact
draft overlay, reached dependencies, canonical scenario and bound inputs.
The correlated receipt establishes the executable closure for the exact
proposal and validated read set. A blocker, missing evidence or mismatched
receipt leaves the proposal absent.

The `HostObservationPort` receives the independently observed
`SysengUC15Interface::AgentAttempt` and returns `AttemptReport`. The trusted
observer identifies the actual route, profile, attempt and operation.
The broker derives the operation name from the cataloged tool and the
request fingerprint from the exact typed call. Before effects, the gateway
matches both to the independent observation under the same authenticated
project, caller and attempt. The broker reads approved workflow policy for
that attempt. The gateway combines the policy with live tool availability
and the observed route. The report carries the modeled blocker and its named
tool or step where applicable. If the broker or tool is unavailable, the host
reports the actual attempt and applicable missing prerequisite from
independently available current evidence. Unestablished evidence blocks the
effect.
[R-UC15-01–04](../model/requirements/UC15_requirements.sysml) ·
[VC-UC15-01–04](../model/verification/UC15_verification.sysml)

## Broker and provider contracts

`WorkflowDispatchPort` carries a typed workflow call and authenticated caller
to its assigned owner. Agent dispatch also carries the independently matched
attempt. The owner proposes effects in order and stages its typed reply when
available. It requests provider work through the same gateway connection,
which returns observations, store receipts, and effect outcomes under the
broker-assigned invocation ID. The gateway checks the request against the
authenticated scope before forwarding it. A model exercise or linked check can
therefore be authorized before the workflow has its final reply. For agent
effects, the gateway resolves the
controlling workflow, tool and step from the approved project configuration.
The final check and effect share the broker's policy synchronization boundary.
Independent edit rules apply to each affected operation.

### UC01 early simulation

`syseng simulate-early --stage <stage> --revision <key> --fingerprint <fingerprint> --scenario <id>`
selects a retained revision and one agreed scenario. The request contains
`revision` with `stageName`, `revisionKey` and `fingerprint`, plus `scenarioId`.
The native `engineer.workflow` request payload uses operation
`simulate-early` and the typed request as `request`. The current UC06 payload
and other channel contracts retain their existing wire shape. The gateway
accepts the operation from verified engineer ingress and uses the
broker-assigned workflow invocation ID as the early attempt ID. The current
authenticated project, caller, route, exact call and invocation determine
the `observeIntent` evidence. Design Control binds a single retained occurrence
to that invocation and resolves `selectScenario` from the current design authority.
A stale or ambiguous choice follows the model's blocked or unavailable paths.

Design Control uses the existing gateway dispatch connection for typed
`EarlySimulationCall` and `EarlySimulationReceipt` exchanges. The gateway
matches each to the outstanding request, its typed operation and the
retained invocation and target. Design Control assigns each owner request ID
within the gateway-assigned invocation. The gateway registers it once on
the admitted Design Control route. A call carries exactly one of `admission`,
`launch` and `terminalLookup`. A receipt carries exactly the corresponding
member, even if its observation is unavailable. Absent, conflicting and
mismatched members cannot authorize an effect. Design Control keeps the
exact owner agreement returned by `selectScenario` for the invocation and
sends it as `admission.atSelection` on the protected exchange. The gateway
reads the current Design Control owner agreement and independently reads
the current Project Records agreement. It checks the project, exact offer,
revision, qualified scenario, executable closure, inputs and expectation
against the retained selection. The gateway keeps its matching Records read
with the authenticated invocation. Missing owner or Records authority or a
superseding offer blocks admission, including when the revision and
scenario name are unchanged.
At launch, the gateway matches its own unconsumed admission and compares
its exact agreement with fresh owner and Records reads. The final reads,
comparison and marking of that invocation's single entry as used share
the owner invalidation boundary. Replay or another admission on the same
invocation cannot restore entry eligibility. An owner
reopening or committed supersession that wins before entry makes the old
agreement unavailable even if its retirement notice is still queued. The shared `modelRequest` lane
rejects both early simulation operations for every owner. Generic forwarding
and any owner other than Design Control cannot enter this route. Duplicate
submissions, late replies and unknown launch outcomes cannot dispatch a
second time or trigger a new attempt automatically.

The gateway allocates a separate gateway-owned provider exchange and sends
`launchEarlySimulation` to ModelAdapter through the existing model evidence
port. It constructs the runner payload from the agreement that passed the
live effect check. The call binds the authenticated project, immutable
materialization and canonical entry to that exact `executableScenario`,
including its verified closure, bound inputs and independent expectation.
The gateway checks the outgoing payload against its bound record before
dispatch. Before full assembly, this materialization can
differ from the base snapshot. ModelAdapter checks the actual base, overlay,
dependencies, qualified scenario and inputs at entry and reports
`earlySimulationStart` only from an independently observed matching start.
The gateway compares that observed closure, revision, canonical entry and
materialized scope with its bound request. A dispatched request or started worker process alone
supplies no simulator start. A verified gateway denial and an unknown
entry outcome remain distinct in the launch receipt. For a
confirmed run, `observeEarlySimulation` reads terminal evidence for that
exact run and target without dispatching a simulator. Each response carries
its verified scope and matches the outstanding exchange. The gateway passes
only the matching start or terminal observation to Design Control.

The typed reply reports the target and modeled outcome. It retains a
confirmed start when terminal evidence is unavailable. A fresh explicit
engineer request is required after failed or uncertain submission and receives
a new attempt ID and current checks. Transports surface uncertain submission
without automatically assigning a new attempt. Early
invocations leave the retained design approvals and scheduled final-validation
record intact. A malformed request, absent authentication or disabled
operation uses the workflow channel error. A valid refusal or unavailable
result on a dispatched invocation returns the typed reply.

### Snapshot resolution and evidence exchange

For UC03 and UC06, the gateway forwards the scope selection values from the
admitted caller request through the resolution messages on the existing
evidence ports. Each provider resolves the selection under the authenticated
caller's project. ModelAdapter establishes
the immutable model snapshot and exact model entry. RepositoryAdapter
establishes the exact Git revision or immutable worktree manifest. The gateway
adds each successful resolution to the active workflow dispatch. An
unavailable selection leaves the corresponding resolved field absent.

The gateway assigns an `EvidenceExchange` for each outstanding provider
request within an invocation. Its association records the actual provider,
operation, scope, model entry and selection where applicable. Providers echo
the exchange on their response and return their verified scope. The gateway
accepts the response once for that exchange and rejects mismatches and late
responses. Model and repository evidence sent for a UC03 or UC06 workflow
invocation requires an exchange, including when two calls share the same snapshot.

For UC03, `inspectStructure` returns the read-only `SubmittedModel` at the
bound entry and scope. A readable response enumerates every matching
component identity. Each category carries its established entries and a
completeness flag. A known empty category is complete. An unavailable or
incomplete category carries the gap for the workflow to report.

For UC06, `inspectFeatures` returns model-owned action, outcome and supported
symptom-relation facts from the bound model entry. Two established matches
prove ambiguity even when the search is incomplete. A complete empty result
establishes no match. A proven unique match can carry partial facts and gaps.
An incomplete lookup with fewer than two matches and no proof of uniqueness
uses the existing execution failure reporting. After a unique match, the repository request carries that
canonical feature key in `selection` and its exact `relatedModel` entry.
RepositoryAdapter returns qualifying `RealisationEvidence` links in `links`
only when it can verify the selected feature, model entry and action identity
against the bound repository scope and graph generation. Code Evidence accepts
only links with the matching `matchedModel`, `matchedFeatureKey` and verified
graph evidence. It retains established model context and reports missing
links alongside it.

### Planning admission and save evidence

The gateway supplies internal admission proof to the Planning owner for the
authenticated project, principal, role, request and invocation. It obtains the
request owner and prior-effect authority independently. The request must have
no unresolved earlier effect, including after reconstruction. A retry submitted
while an effect is pending goes to the owning queue. Before admitting it,
acquire new evidence of the current accepted record. The owner emits the
selected queued invocation on `planningRetryReady`; the gateway binds the
new admission exchange to that notification and matches the original request
ID in its typed continuation body to the same owner. Each refused retry carries
its own invocation and recipient.

Bind record lookups, the immutable model revision, current rule configuration,
and resolution of that exact configuration to the active admitted invocation.
The Planning owner supplies the live accepted record; Project Records supplies
the durable record and current configuration; ModelAdapter supplies the
independently pinned model evidence used for rule resolution. The Planning
owner retains rule interpretation. Each typed read receipt echoes the exact
query, authority and exchange, and carries its payload identity and the
accepted state, pin or configuration identity where applicable. The
revision lookup names the exact revision requested. A durable legacy record
can be read and held. Correction or rule retry still requires independent
evidence of its original immutable pin. A retained-candidate save retry keeps
the prior plan without reacquiring missing model evidence. A checked absence in the correct scope
may select its modeled domain reply. Missing, stale or mismatched evidence
leaves the accepted state intact and takes the operation-error path.

For a save, the Planning owner proposes its exact admitted record and candidate.
The gateway authorizes the effect and opens one store exchange under the
authenticated dispatch. Its association includes the broker-assigned effect
identity, request, retained revision pin and immutable payload identity.
Compute the payload identity as the lowercase hexadecimal SHA-256 of compact
UTF-8 JSON for this ordered tuple. Use Go `encoding/json.Marshal` with its
default escaping, no extra whitespace and no final newline. The encoder
validates every string as UTF-8 before marshaling. The tuple has no map fields.

```text
["syseng-plan-save-v1",
 [projectId, principalId, role],
 requestId, pinnedRevisionKeyOrNull,
 [requestId, callerId, modelRevision, scenarioSelections, unresolvedSelections,
  closed, rulesUsed, tasks]]
```

Each rule is `[content, [[dependent, prerequisite], ...]]`. Each task is
`[sourceElement, prerequisites, observableOutcomeOrNull, actions, components,
interfaces, verificationCases, gapNotes]`. Collections encode as arrays,
including established empty collections. Encode an absent retained legacy pin
or optional outcome as JSON null. A retry never acquires a replacement pin.
Project the retained inputs and the admitted candidate into the completed
request record with its stored closed bit set. A verified publication receipt
is still required before the owner accepts closure.

Planning projects its intent into the existing project record update. The
gateway computes the identity from the supplied intent, and the record service checks
it against the exact update in the same transaction that stores request and
plan. The gateway independently matches the pin to the Planning owner's held pin.
Both sides derive the payload identity from the record and candidate that will
actually be committed. Every accepted observer response must match this
outstanding exchange, the authorized operation, and the actual records
provider. Retire the write exchange after its matched response or verified
exchange expiry. Keep the original effect fenced across restart. Retain the
receipt identity, authoritative status and original diagnostic bytes only
when the store provides a coherent committed or not-committed result.
For non-commit, the original blocker bytes must also be present and verified
before either path can retain the result. A missing, unresolved or contradictory
response leaves the receipt slot empty.

The gateway may then issue a read-only `planningSaveRead` through Project
Records for the same effect, using a separate one-use exchange. It matches
the actual provider, the outstanding read, and the original authenticated
write association, including the exact payload and pin. The provider reads
the original effect's recorded outcome. Record absence alone proves no
non-commit. A missing or unproved outcome consumes no receipt slot and permits
another independently matched read. Record an established outcome only while
the effect is still unresolved, the write has retired and the receipt slot
is empty. Consume the matched read and compare and set the slot under the
effect's synchronization boundary. Later reads and publication preserve the
retained receipt. Recovery never issues another save for the fenced effect.

The authoritative receipt claims committed, not committed, or unresolved. The
record service carries raw diagnostic bytes as standard padded base64 on the
planning store result. The gateway decodes them before any text decoding.
Require valid UTF-8 and at least one graphic non-space Unicode character.
The gateway attests the full original text for that receipt and matches it to
the exact original reply detail. A provider or caller cannot supply its own
verification claim. Pass the modeled owner event only after matching the
receipt, request, invocation and recipient. A confirmed save requires separate
publication evidence that the exact ordered result and original request ID
reached the same caller. Observe the request ID in the delivered reply.
Missing, contradictory or unproved settlement leaves retry and accepted closure
unresolved. Verify the actual producer and transport when binding the callback.

Planning supplies the original admitted work and owner state in
`planningCheckpoint` before the gateway dispatches the write. Atomically
persist the exact checkpoint against the authenticated original association and
its fence. Verify its immutable pin and recomputed ordered completed payload.
The checkpoint identity binds the exact versioned UTF-8 context bytes and
the ordered acknowledged queue and dispatches. Encode the context in
standard padded base64 and record the original typed admission variant.
Planning verifies those bytes and decodes them to its private typed event. Retain the
same original effect and candidate as the checkpoint advances to include newly
queued authenticated submissions. A checkpoint append preserves the exact
original work, prior accepted record, owner identity, pin and invocation history.
It adds only the ordered authenticated queue entry. Durably record the new queue
before acknowledging each waiting submission. In that same transaction retain
the exact original authenticated dispatch of each queued invocation, including
project, principal, role and typed continuation with its ordered corrections.
The compact Planning queue references those dispatches. Re-admission after
recovery uses the exact original retained body and authenticated scope, and
obtains a fresh exchange and current provider evidence.

When recovering, verify the current checkpoint and match its digest and
original association against the authoritative read and local evidence. Claim
one rightful receiver for the original effect. Send `planningRestore` and
observe that it has entered reconciliation before delivering the stored
settlement. A receipt may be definitive before the owner restores. Preserve
and replay that same proof after each restart until matching owner application
is durable. The provider can report definitive non-commit after expiry only
when it has established that the retired write cannot commit later.
To retire the original exchange, the independently established sole gateway
owner issues a governed record update with the exact `planningSave`
association and an absent `planning` record. After ruling out an outstanding
write, Project Records atomically checks the current fenced association and
absence of an authoritative settled result. It records the terminal original
non-commit receipt without writing or reissuing the plan. A conflicting or
already settled exchange preserves the existing result. Recovery then uses a
new independently matched read of the original effect.

Persist accepted state and dispositions of acknowledged waiting submissions
together with `planningApplication`. If the owner has already applied the
outcome, the recovery read returns its durable acknowledgement and the gateway
completes the recorded dispositions with their original correlation. Before
releasing the fence, match the original exchange, receipt and current
checkpoint to the acknowledgement and independently verify the exact durable
accepted state and queue dispositions. Compare the current checkpoint identity
from the same authoritative read as those exact observations. Committed closure
records the addressed refusal for every durably queued submission in order.
Confirmed non-commit preserves the acknowledged queue in order for continuation.
Serialize queue append, owner application and fence release on the same
per-effect ownership boundary. Each append and application compares the
expected checkpoint revision against the actual current revision in the
atomic update. If an append wins, settlement uses the updated queue or keeps
the fence. If settlement wins, that submission routes to the settled owner. A failed, lost or mismatched
acknowledgement leaves the original effect fenced.

After actual caller receipt, the gateway durably records independent
`planningPublication` against the original authoritative commit and verifies
the acknowledged publication identity before delivering the owner outcome.
Project Records compares the exact original association, store receipt,
delivered request ID, ordered plan and accepted state identity. After the
delivered ordered plan has been verified against the original completed-plan
payload identity, compute the publication identity as lowercase hexadecimal
SHA-256 of this compact UTF-8 JSON tuple. Use Go `encoding/json.Marshal`
with default escaping and no final newline.

```text
["syseng-plan-publication-v1",
 [invocationId, exchangeRequestId], [projectId, principalId, role],
 effectId, planningRequestId, payloadId, pinnedRevisionKeyOrNull,
 storeReceiptId, acceptedStateIdentity, deliveredRequestId]
```

A publication is immutable once retained. Committed owner application must
compare this retained proof to the original effect, store receipt and accepted
state identity within the same transaction that records the owner application.
Recovery reads it independently alongside the
original receipt and current checkpoint and restores the owner before
replaying the same verified proof. Receipt, publication and accepted owner
application remain distinct durable observations. A missing publication
still leaves committed closure unestablished.

The LocalBroker saves from the governed retained request path when
`SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS=1`. The flag defaults off. LocalBroker
owns the flag and removes it after native UC02 qualification and approved
rollout. A durable store receipt alone keeps accepted closure pending.
The protected unbuffered Go workflow channel provides a local delivery
observation. Native transports still require their separately verified
caller receipt evidence.

### Standalone design review evidence

For UC07, the gateway resolves the authenticated engineer's model selection
and binds `inspectDesignReview` to the verified project, immutable snapshot,
canonical entry, operation and outstanding exchange. ModelAdapter returns its
independently verified entry in `designReview`, and the outer result carries
the verified scope and exchange. Accept one matching response for the
outstanding request. Reject mismatched or late responses, including responses
for a different entry in the same snapshot. The resolution call declares
`inspectDesignReview`, and its response carries one outcome. A successful
resolution supplies `bound`. An observed selected-model read failure after the
provider verifies scope supplies `readFailure` with that scope and its reason.
Invalid selection, correlation, authority or provider configuration supplies
the execution `blocker`. The gateway forwards only a matching `readFailure`
as `designReviewReadFailure` to the existing UC07 read blocker path.

ModelAdapter reads the selected entry and the source files required to resolve
its references. It attributes facts to the entry and explicitly reached
elements from those files. It verifies applicable concerns, requirements and
constraints and the design and criterion endpoints of each supported directed
link. Supported relationship evidence includes `Dependency` and positive
`SatisfyRequirementUsage` with verified endpoints.

Each selected root can directly own one `ReviewExpectations` usage and must be
its sole annotation target. Both lists contain literal strings or explicit
empty collections. Duplicate declarations are invalid. An absent declaration
supplies no declared expectations. A
readable empty entry can supply empty material. An invalid declaration,
unverified inventory or mismatched exchange follows the existing execution
error path. An observed selected-model read failure follows the existing read
blocker path. The workflow compares the established material with the
supported expectations and retains material when an expected fact is absent.

### UC08 scenario preparation and execution

For UC08, the gateway forwards the admitted `modelKey` to ModelAdapter on
`resolveExerciseModel`. ModelAdapter resolves it within the authenticated
project's immutable model selection and returns the exact entry on
`resolvedSelection`. The gateway binds that selection to the invocation.
UC08 provider calls carry a matching `EvidenceExchange`. A typed
`readFailure` from the authenticated project and immutable scope supplies
the `readModel` reason and ends preflight. A generic `blocker` reports an
execution failure, as do missing, stale, mismatched and malformed results.

`prepareExercise` uses the bound entry, scope and exact ordered inputs. It
checks model access, scenario identity, required inputs and start behaviour
in the approved order. A blocked preparation has a reason and no binding.
Missing input and missing start behaviour also carry the canonical scenario
identity established by scenario resolution. Ready preparation requires the
canonical identity, a binding for the exact invocation, selection and input
set, and an absent reason. Preparation performs no scenario execution. Model
Review and Execution maps each result to its matching preflight step.

The gateway authorizes `exercise` for the exact prepared binding, model entry
and ordered inputs under the existing authenticated route. The exercise
remains available independently of design or change approval. ModelAdapter
atomically claims one launch per invocation and correlates the authorized
call, actual start and observations to one native session. A duplicated
delivery preserves the accepted launch's outcome when available. An unknown
outcome is an execution failure. A fresh authenticated submission gets a new
invocation and binding.

`scenarioExecutionStatus` is required on an exercise result. `notStarted`
requires affirmative no-start evidence, a blocker and absent observations.
`completed` requires positive completion evidence, present observations and
an absent blocker. `interrupted` requires present observations and a blocker,
which supplies the workflow's stop cause. A confirmed start before the first
recorded observation can carry an empty observation record. Missing,
unestablished or contradictory terminal evidence is an execution failure.

The runner maps admitted values to the selected scenario's declared input
types and records observed action identities, state changes and outputs in
order, preserving repetitions. Qualification checks both stops between
runner observation boundaries and interruption within an outstanding command.

#### Private native scenario session

ModelAdapter opens a dedicated child process for one authorized execution on
`NativeScenarioExecutionPort`. Before launch, the adapter establishes the
platform-specific identity of the actual executable image the child will run
and prevents image substitution between verification and launch. It applies
the existing worker confinement and cleanup policies. The Operation Gateway
remains the source of launch authority. The adapter binds the exact authorized
exercise request and atomically consumes the preparation before any child
launch. A duplicate can use only the original proven receipt. A missing
receipt or adapter recovery cannot authorize another launch for the same
binding.

The session sends one UTF-8 JSON Lines object per command or evidence frame.
Commands go to child stdin, evidence goes to stdout, and diagnostics go to
stderr. A command has `kind` and `binding`. Evidence carries the same
`binding`, `kind` and a contiguous `sequence` starting at 1. The binding
contains `exchange` with its `invocationId` and `requestId`, the
`preparedBindingId`, the `modelDigest` and the canonical `scenario` identity.
ModelAdapter accepts evidence only from the child it started for this exact
binding and uses existing worker and provider limits for reads, buffering,
deadlines and process-tree cleanup.

The first command is `launch`. It carries the bound `selection`, the exact
immutable `sources` and the prepared `inputs`. `selection` contains `scope`
and the canonical `modelEntry`. `sources` is an array of `SourceFile`
objects with a project-relative `path` and exact UTF-8 `contents`, ordered
by path and with unique paths.
`modelDigest` is the lowercase SHA-256 of the UTF-8 JSON bytes of this array
as transmitted. The adapter binds the same digest to preparation and launch.
Before admission, the child verifies the digest and loads only the supplied
model bytes with its pinned standard library. The selected entry identifies
the bound model and must occur in the supplied source set. The child resolves
the canonical action definition or usage uniquely across that source set,
including sibling files selected during model preparation, and validates the
complete input array against the resolved action. Each `inputs` entry has
`feature`, `declaredType` and `value`.
The flat array preserves submission order and repetition across features.
The provider forms native input groups only after validating that array.
`value` contains the pinned OpenSysML protobuf JSON `Value` object directly,
including its typed sequence variants. The modeled `encodedValue` projects
to that object without a JSON string or wrapper. The model applies its own
defaults and multiplicity rules to omitted features. The single optional
`cancel` command has the same binding and can arrive during loading or
execution. The native admission boundary arbitrates cancel and executor
entry. A cancel that wins before entry produces an affirmative `notStarted`
frame. When entry wins, the provider emits `admitted` and handles cancel as a
cooperative stop request for the admitted run.

| Evidence kind | Required payload and meaning |
| --- | --- |
| `admitted` | First frame for actual accepted native executor entry. The provider writes it before any modeled effect, including effects performed during initialization. If the write fails, the provider stops before any effect. |
| `observed` | `observation` carries a native kind, canonical model `element` and native `performance` identity. Its kind is `actionEntry`, `stateEnter`, `stateExit`, `stateTransition`, `send`, `accept`, `assignment` or `output`. A transition includes `sourceState` and `targetState`. For assignment and output, `element` is the canonical feature and `value` is its typed protobuf JSON object. |
| `notStarted` | Sole frame with an affirmative pre-entry refusal and its `reason`. The adapter may also establish no start itself when it positively denies launch before starting a process. |
| `completed` | Final frame establishing native completion after admission and all committed observations, including available outputs. |
| `interrupted` | Final frame establishing an observed native stop after admission, with its `reason` and all observations committed through the stop. |

The stream preserves native record order across actions, state dispatch and
outputs. Report `actionEntry` when native execution enters the action body.
Token arrival at a node supplies no action entry evidence. Canonical
element identities identify the actual node in the bound model even when
display names repeat. An unnamed element identity
includes the exact snapshot-relative source path, UTF-8 byte offset and byte
length. When nodes share a span, the identity also carries the canonical node
discriminator from the bound model. Performance identity distinguishes
concurrent or repeated executions of the same element.
Published evidence must be a committed prefix of the native run. A rollback
cannot silently remove or reorder an observation already sent to the
adapter. The terminal kind is fixed once the native outcome commits before
encoding. A committed completion takes precedence over a cancel that arrives
before the completion frame is written or later. A stop before the first
observation can still establish an interruption with empty observations.
A cancel request, exit status or
forced process stop alone supplies no terminal evidence. The adapter accepts
a terminal receipt after the supervisor confirms natural evidence-stream
closure within the existing deadline and there are no bytes after the terminal
frame. A forced stream close supplies no closure proof. A malformed, missing,
mismatched, duplicate or out-of-order frame, an invalid terminal transition,
or an incomplete evidence stream leaves the result unestablished. The adapter
returns the existing execution failure and withholds unverified observations
in those cases.

### UC09 exact endpoints and correspondences

The engineer submits the endpoint kind and selection with the model entry
and repository selection on the existing `syseng trace` call. The gateway
records the admitted call under the authenticated engineer and forwards its
submitted selections on the existing model and repository resolution
exchanges. ModelAdapter resolves the selected model snapshot and entry to a
verified immutable snapshot and canonical entry. RepositoryAdapter resolves
the submitted repository key to an immutable snapshot. With `bindTraceGraph`
enabled, it independently establishes the graph generation for that snapshot
when available. The graph receipt carries either the nonempty generation or
`unavailable = true` with the generation absent.

The gateway correlates each resolution with the exact outstanding call by
its authenticated adapter and operation, invocation and request IDs, and
expected response variant. It accepts a resolved scope only for the
admitted project and requires a nonempty immutable snapshot, a nonempty
canonical model entry for model resolution, and a well-formed graph receipt
for repository resolution. A submitted key or entry can be an alias. The
gateway adopts the independently resolved values from the accepted replies
and binds them to the existing `WorkflowDispatch` for this invocation.

Each subsequent evidence exchange records the authenticated caller and project, actual
invocation and operation, expected provider and response variant, and
applicable request fields. The typed `TraceEvidenceBinding` carries the exact
endpoint kind and submitted selection, adopted model entry and immutable
model and repository scopes, and graph receipt. A provider independently
checks the applicable observed pins and echoes the exact binding. The
gateway also matches the outer scope and `EvidenceExchange`, the original
resolved endpoint when supplied, and the exact proposed action IDs on a
verification reply. Each UC09 exchange, including selection resolution,
requires the one typed response variant for the outstanding operation and
provider. The gateway chooses the acceptance check from the recorded
request. It checks the call's required typed inputs before forwarding.
Other variants and generic payload fields must be absent from UC09
evidence responses. A repository lookup for an available graph returns
its independently observed, nonempty generation in the outer
`RepositoryEvidenceResult.graphGeneration`. The gateway requires an exact
match even for an authoritative empty result. A lookup with an explicit
unavailable graph receipt returns no outer generation. The gateway accepts
one well-formed matching response while the request is outstanding.
Wrong envelopes, absent or unexpected variants, unauthorized or unverified
scopes, contradictory evidence, transport failure, cancellation, duplicate
and late delivery use the existing execution error path. The gateway
consumes an accepted response once. Rejected or canceled exchanges yield no
evidence. A closed exchange cannot change the retained reply.

ModelAdapter handles `resolveTraceAction` for `actionEndpoint`.
RepositoryAdapter handles UC09 `traceSelection` for `functionEndpoint`.
Each returns the exact canonical identities it independently established from
the bound source for that kind and selection. Count distinct identities.
Complete enumeration of one identity proves uniqueness. Alternatively, a
direct uniqueness proof names the sole distinct established identity.
A supplied proof that conflicts with established identities invalidates
the response, including when enumeration is complete.
Complete empty results and two or more distinct matches lead to clarification.
Incomplete evidence without uniqueness also leads to clarification, even
when it contains a single established candidate. Under a verified unavailable
graph receipt, a selected function lookup supplies only empty, incomplete
evidence without a uniqueness or outside-scope proof and projects to the
existing clarification reply. ModelAdapter can still establish a selected
action from its bound entry.

Once selection is unique, `traceLinks` asks RepositoryAdapter for directed
function-to-action candidates for that exact endpoint. A selected model action
has already been independently established by ModelAdapter in the exact
bound entry. RepositoryAdapter verifies the corresponding functions and
their action-to-function bindings at the immutable repository revision and
graph generation. For a selected repository function, RepositoryAdapter
independently establishes its exact identity and supplies the proposed
action identities in its directed pairs. `verifyTraceActions` asks
ModelAdapter to verify each proposed action in the exact bound model entry.
Its reply can supply only a subset of the exact requested action identities.
Both directions require independent evidence of the function, action and
directed relation under the invocation's pins. Code Evidence admits a
`RealisationEvidence` link only after those checks and retains qualifying
links when other counterpart facts are unavailable. A correctly bound
response with no qualifying links yields the existing trace gap. A link
lookup for a verified unavailable graph supplies an empty set and projects
to that same gap for a resolved action.

Only affirmative evidence of the exact resolved endpoint's non-participation
in the applicable pinned trace scope qualifies as `TraceOutsideScopeProof`.
It identifies the endpoint and the owning provider's canonical scope
evidence. A missing or unverified relation supplies no affirmative
evidence. Code Evidence sets `knownOutside` only from accepted proof for
that unique endpoint. A gap without such proof has an absent
`outsideScopeFor`. A qualifying in-scope relation and an affirmative
outside proof for the same pinned endpoint are contradictory.

Code Evidence projects accepted evidence into the existing lifecycle. A
proven unique endpoint supplies one `TraceEndpoint` to reach
`AssessResolvedTrace`. Established ambiguity supplies distinct matches.
Unresolved selection without established ambiguity supplies an empty match
set. Each valid modeled outcome produces and retains one reply. A
clarification followed by a corrected selection starts a fresh invocation.
UC09 uses the dedicated evidence variants on the existing provider port
pairs. [Selection and graph contracts](../model/architecture/interfaces/UC09_trace_selection.sysml) ·
[Directed correspondence contracts](../model/architecture/interfaces/UC09_trace_correspondence.sysml) ·
[Resolution acceptance](../model/architecture/interfaces/UC09_trace_resolution_receipts.sysml) ·
[Repository receipt acceptance](../model/architecture/interfaces/UC09_trace_repository_receipts.sysml) ·
[Model receipt acceptance](../model/architecture/interfaces/UC09_trace_model_receipts.sysml)

The Stage 9 example named `outOfScope` selects `function` and expects
counterparts. The focused UC09 workflow and lifecycle traces exercise a
resolved outside endpoint and a separate unknown-scope gap. Provider
qualification still needs affirmative and unknown-scope controls through the
actual authenticated evidence exchange. [Stage 9 examples](../tests/model/verification/UC09/Stage9_UC09_modeled_fixtures.sysml)

### UC12 change evidence

For UC12, `syseng_assess_impact_with_evidence` selects the enriched Code
Evidence lifecycle through the existing Agent MCP and Operation Gateway
ports. The gateway independently matches the authenticated attempt and
binds each repository selection to the caller's project and immutable
revision or worktree manifest. The legacy `syseng_assess_impact` operation
continues to select its existing workflow and schema.

Use `kind: proposed` with an optional `proposal`, or `kind: completed` with
an optional `completedBase`. Supplying the other mode's field is an input
validation error. Preserve the requested `targets` in the assessment,
including unresolved targets. A missing mode-specific field yields a named
change-evidence gap. With `proposed`, the repository is the selected snapshot.
With `completed`, it is the observed resulting snapshot.

Code Evidence validates proposed premises against the selected snapshot
before normalizing them. A removal or replacement must uniquely identify an
existing relation. An added identity must be new unless a replacement
explicitly supersedes the same identity. Both endpoints must resolve in the
effective element set, including explicitly introduced elements. Element
introductions must identify new elements and removals must identify
existing elements. Keep repeated facts through qualification. Duplicate or
conflicting facts, unexplained identity collisions and unresolved endpoints
leave named gaps. Include only qualified
facts in `appliedProposal` and attribute them to the supplied proposal.
The interface accepts structured premises and derives no graph facts from
descriptive text.

For a completed change the gateway resolves the base separately using the
same authenticated project. Both immutable identities are required before
comparison dispatch and completion. The existing `RepositoryEvidencePort` carries
the snapshot lookup and the separate typed comparison through the optional
`uc12` payload on its request and result. Use `ReadImpactSnapshot` with
`ImpactSnapshotObservation` for the lookup and `CompareCompletedImpactChange`
with `CompletedImpactComparison` for the comparison. The envelopes carry the
head scope, exchange, graph generation, dependencies and gaps. The comparison
payloads carry the admitted base and the reply carries its graph generation,
observed delta and disputed relationship identities. Legacy requests and
results omit `uc12`. Every resolution,
lookup and comparison has its own `EvidenceExchange` bound to the active
invocation, exact outstanding request, actual provider and applicable
scopes. The snapshot lookup and comparison accept only their corresponding
typed results. A comparison response must echo both admitted scopes before
it can close the exchange, including when it names a gap and carries no
delta. Accept each matching response once. A present delta requires
independently verified graph generations for both scopes. The comparison's
head generation must agree with the admitted snapshot evidence. A verified comparison can establish an empty delta. The provider
returns observed changed elements and relations for this comparison and
leaves the UC11 `change` result unused. Use observed changes to establish
direct effects, including endpoints of supported observed removals. An
introduced relation can support a downstream path when its origin is an
established direct effect or is reachable from one. Name each introduced
relation whose origin remains unreachable. Check reachability on the same
verified head used for downstream assessment, with disputed relationships
and edges incident to removed elements withheld.

Keep unavailable, stale, mismatched and disputed evidence visible as named
gaps. Exclude disputed relationships before deriving direct effects or
downstream paths, including when a removal would otherwise establish a
direct effect at either endpoint. Exclude witnesses that depend on a
contested supersession or touch a qualified removed element. The
qualified removal withholds incident edges even without a separate
dispute. Retain independently supported effects and paths even when the separate
comparison fails. Only a verified presentation of
the retained assessment can release the reply. It includes named change
evidence, target and dependency gaps, and the scope and premise attribution
applicable to the result. Clarification starts a new invocation and new
provider exchanges.

### Shared provider exchanges

| Port | Exchange and evidence owner |
|---|---|
| `ProjectRecordsPort` | The broker selects authenticated project records and requests commits. Policy reads carry the matched attempt and return stored workflow policy for its operation. The store owns the commit receipt, including any save blocker. Planning commits the request and candidate together. |
| `ModelEvidencePort` | OpenSysML loads, checks or exercises the pinned model. The adapter returns resolved evidence, exact draft fingerprint where applicable, diagnostics, observations or a blocker. |
| `RepositoryEvidencePort` | The provider binds the project, immutable snapshot and matching graph generation to its evidence. Generic operations can report unavailable or stale evidence as a gap. UC09 uses its typed acceptance rules above. |
| `VerificationExecutionPort` | The gateway supplies the resolved case, linked functions, registered check and intended build. The isolated runner supplies launch and termination evidence, observations and the actual tested build. Model Review and Execution evaluates those observations against the case criteria. |

For UC01 the gateway reads the pending `checkedScenarioOffer` on the
protected review, or reads `scenarioAuthority` using `scenarioSelection`
for the authenticated project's exact early revision and qualified scenario.
Design Control issues, accepts or retires through `scenarioUpdates` in the
existing `ProjectRecordUpdate`. The gateway independently binds issue to the
actual checked offer and preflight on the observed protected owner route.
First issue compares against absence and returns an unagreed pending offer.
Replacement compares against the exact retired prior offer under the same
owner order and requires the newer validation sequence from the checked
owner ledger. Acceptance compares the expected offer, project, reviewer,
revision and verified issued terms. Exact replay returns duplicate.
Conflicting or stale comparisons preserve existing evidence. Retirement
compares the independent reopening or committed reassessment witness from
Design Control's invalidated owner occurrence. The store commits the design
change and affected retirement tombstones with any corresponding replacement. After authorized
invalidation the old agreement is unavailable to reads, and late retirement
delivery or replay cannot make it current again. `scenarioOutcomes` follows
the update batch order. `issuedScenarioOffers` reports the committed pending
offers from issue changes. Empty or absent optional scenario fields preserve
existing review and record use.

The controlled UC05 Rust entry point uses a reserved source receipt. It
contains one root unit with one qualified `main` action owned by that unit.
The signature and dependency set are empty, and the body expression is
absent. A gap-free receipt of this exact shape attests that the producer
verified that the action specifies no executable work. A producer may emit
this shape without a gap only after establishing that fact for the bound
selection. A producer that cannot establish it supplies an attributable
gap. The current ModelAdapter reports an imperative-behavior gap for
`ActionDefinition`.

### Follow-on effects

Follow-on effects require their own authorized path.

| Effect | Tool and step source | Effect owner |
|---|---|---|
| Open source at a UC13 edit location | The approved project's required read tool and permitting step for a target from the complete reply at the pinned snapshot. | Gateway and scoped repository access |
| Apply a UC03–UC05 structure, scaffold or generated file | The approved project's required apply tool and permitting step for the exact artifact. Applicable independent edit rules are checked at commit. | Gateway |
| Start a model exercise or linked check | The authenticated engineer's UC08 or UC10 command selects the exercise or linked case. The agent-triggered UC01 scheduled simulation requires its applicable approved tool and step. The engineer's UC01 early simulation uses the separate governed launch contract above. | Gateway and model adapter or isolated test runner |

The draft assigns each effect an owner and a source for its permitted route.
An effect with an unresolved tool or step remains blocked. Stage 8 qualification
will verify the actual routes, role identity, outage reporting, and the
UC02 reconnect and reply-loss cases on the target clients.
