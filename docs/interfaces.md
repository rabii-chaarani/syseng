# Syseng Stage 7 interface contracts

Revision A is the interface draft for UC01–UC15. The engineer workflows and
review decisions use separate, authenticated logical channels over the same
protected local broker endpoint. The engineer workflow channel serves
engineer-originated UC02 and UC06–UC10 calls. UC15 evaluates independently
observed agent attempts.

## Workflow operations

The request and reply columns name the model payloads. Each MCP tool has its
own named input and output schema. The CLI renders the corresponding typed
reply. The operation names are the candidate wire mapping for this draft.

| Use case | Channel | Operation | Request item | Reply item | Requirements and verification |
|---|---|---|---|---|---|
| UC01 | MCP | `syseng_design` | `SysengUC01Interface::DesignCall` | `SysengUC01Interface::DesignReply` | [R-UC01-01–11](../model/requirements/UC01_requirements.sysml) · [VC-UC01-01–11, E2E](../model/verification/UC01_verification.sysml) |
| UC02 | MCP and CLI | `syseng_plan_start` and `syseng plan start` | `SysengUC02Interface::StartPlanning` | `SysengUC02Interface::PlanningReply` | [R-UC02-01–11](../model/requirements/UC02_requirements.sysml) · [VC-UC02-01–11, 13–14](../model/verification/UC02_verification.sysml) |
| UC02 | MCP and CLI | `syseng_plan_continue` and `syseng plan continue` | `SysengUC02Interface::ContinuePlanning` | `SysengUC02Interface::PlanningReply` | [R-UC02-02–04, 10–11](../model/requirements/UC02_requirements.sysml) · [VC-UC02-02–04, 10–11, 13–14](../model/verification/UC02_verification.sysml) |
| UC02 | CLI | `syseng plan rules` | `SysengUC02Interface::ConfigurePlanningRules` | `SysengUC02Interface::PlanningRuleReply` | [R-UC02-01, 04](../model/requirements/UC02_requirements.sysml) · [VC-UC02-04, 13](../model/verification/UC02_verification.sysml) |
| UC03 | MCP | `syseng_component_structure` | `SysengArtifactInterfaces::GenerateComponentStructure` | `SysengArtifactInterfaces::ComponentStructureReply` | [R-UC03-01–04](../model/requirements/UC03_requirements.sysml) · [VC-UC03-01–04](../model/verification/UC03_verification.sysml) |
| UC04 | MCP | `syseng_repository_scaffold` | `SysengArtifactInterfaces::GenerateScaffold` | `SysengArtifactInterfaces::ScaffoldReply` | [R-UC04-01–02](../model/requirements/UC04_requirements.sysml) · [VC-UC04-01–02](../model/verification/UC04_verification.sysml) |
| UC05 | MCP | `syseng_generate_source` | `SysengArtifactInterfaces::GenerateSource` | `SysengArtifactInterfaces::SourceGenerationReply` | [R-UC05-01–03](../model/requirements/UC05_requirements.sysml) · [VC-UC05-01–03](../model/verification/UC05_verification.sysml) |
| UC06 | CLI | `syseng investigate` | `SysengEngineerReviewInterfaces::InvestigateFeature` | `SysengEngineerReviewInterfaces::InvestigationReply` | [R-UC06-01–02](../model/requirements/UC06_requirements.sysml) · [VC-UC06-01–02](../model/verification/UC06_verification.sysml) |
| UC07 | CLI | `syseng review-design` | `SysengEngineerReviewInterfaces::ReviewDesign` | `SysengEngineerReviewInterfaces::DesignReviewReply` | [R-UC07-01–02](../model/requirements/UC07_requirements.sysml) · [VC-UC07-01–02](../model/verification/UC07_verification.sysml) |
| UC08 | CLI | `syseng exercise` | `SysengEngineerReviewInterfaces::ExerciseScenario` | `SysengEngineerReviewInterfaces::ScenarioExerciseReply` | [R-UC08-01–03](../model/requirements/UC08_requirements.sysml) · [VC-UC08-01–03](../model/verification/UC08_verification.sysml) |
| UC09 | CLI | `syseng trace` | `SysengEngineerTraceInterfaces::TraceCorrespondences` | `SysengEngineerTraceInterfaces::CorrespondenceReply` | [R-UC09-01–02](../model/requirements/UC09_requirements.sysml) · [VC-UC09-01–02](../model/verification/UC09_verification.sysml) |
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
  state and the private candidate on a failed save. An unavailable revision,
  prerequisite cycle, or blocking model gap closes the request. Unresolved
  selections, missing or unresolved rules, and a failed save have their own
  replies and leave the request open.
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

| Port | Exchange and evidence owner |
|---|---|
| `ProjectRecordsPort` | The broker selects authenticated project records and requests commits. Policy reads carry the matched attempt and return stored workflow policy for its operation. The store owns the commit receipt, including any save blocker. Planning commits the request and candidate together. |
| `ModelEvidencePort` | OpenSysML loads, checks or exercises the pinned model. The adapter returns resolved evidence, exact draft fingerprint where applicable, diagnostics, observations or a blocker. |
| `RepositoryEvidencePort` | The provider binds the project, immutable snapshot and matching graph generation to its evidence. An unavailable or mismatched scope is a gap. |
| `VerificationExecutionPort` | The gateway supplies the resolved case, linked functions, registered check and intended build. The isolated runner supplies launch and termination evidence, observations and the actual tested build. Model Review and Execution evaluates those observations against the case criteria. |

Follow-on effects require their own authorized path.

| Effect | Tool and step source | Effect owner |
|---|---|---|
| Open source at a UC13 edit location | The approved project's required read tool and permitting step for a target from the complete reply at the pinned snapshot. | Gateway and scoped repository access |
| Apply a UC03–UC05 structure, scaffold or generated file | The approved project's required apply tool and permitting step for the exact artifact. Applicable independent edit rules are checked at commit. | Gateway |
| Start a model exercise or linked check | The authenticated engineer's UC08 or UC10 command selects the exercise or linked case. An agent-triggered execution, such as an authorized UC01 simulation, requires its applicable approved tool and step. | Gateway and model adapter or isolated test runner |

The draft assigns each effect an owner and a source for its permitted route.
An effect with an unresolved tool or step remains blocked. Stage 8 qualification
will verify the actual routes, role identity, outage reporting, and the
UC02 reconnect and reply-loss cases on the target clients.
