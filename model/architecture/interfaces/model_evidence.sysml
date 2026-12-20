package SysengModelEvidenceInterface {
    private import ScalarValues::String;
    private import SysengUC01DraftPreparationInterface::*;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import ScalarValues::Boolean;
    private import SequenceFunctions::notEmpty;
    private import SysengWorkflowContracts::*;
    private import SysengModelTypes::*;
    private import SysengDesignTypes::ModelDiagnostics;
    private import SysengUC03Structure::SubmittedModel;
    private import SysengUC06Evidence::FeatureEvidence;
    private import SysengUC07ReviewEvidenceInterface::DesignReviewEvidenceReceipt;
    private import SysengUC08Exercise::*;
    private import SysengUC08ScenarioEvidence::*;
    private import SysengUC09TraceSelectionInterface::*;
    private import SysengUC09TraceCorrespondenceInterface::*;
    private import SysengUC01EarlyObservations::UC01EarlyStart;
    private import SysengUC01EarlyObservations::UC01EarlyTerminal;
    private import SysengUC01EarlySimulationInterface::EarlySimulationRunnerLaunch;
    private import SysengUC01EarlySimulationInterface::EarlySimulationRunnerStart;
    private import SysengUC01ScenarioClosure::UC01ScenarioClosureRequest;
    private import SysengUC01ScenarioClosure::UC01ScenarioClosureReceipt;
    private import SysengUC01ScenarioClosure::BindVerifiedScenarioClosure;
    private import SysengUC01ScenarioAgreement::UC01VerifiedEarlyScenario;
    private import SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute;
    private import SysengUC01ScenarioReviewPayloads::IsProtectedScenarioReviewRoute;

    private import SysengUC02PlanningInputReads::*;
    private import SysengUC05SourceEvidenceInterface::SourceGenerationReceipt;

    enum def ModelEvidenceOperation {
        doc /* Operations of the pinned model provider. */
        enum load;
        enum validate;
        enum exercise;
        enum inspectStructure;
        enum inspectFeatures;
        enum inspectDesignReview;
        enum prepareExercise;
        enum launchEarlySimulation;
        enum observeEarlySimulation;
        enum resolveTraceAction;
        enum verifyTraceActions;
        enum inspectSourceGeneration;
        enum inspectDraftEdit;
    }

    item def ModelSelectionResolutionCall {
        doc /* An admitted model selection forwarded by the gateway under the
               authenticated caller's project. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute snapshotKey : String;
        attribute modelEntry : String;
        attribute operation : ModelEvidenceOperation[0..1] {
            doc /* inspectDesignReview for UC07 and inspectSourceGeneration for
                   UC05 can return a distinguished observed read failure. */
        }
    }

    item def ModelSelectionReadFailure {
        doc /* An observed failure to read the requested entry after the
               provider verifies the caller's project and immutable snapshot. */
        item scope : EvidenceScope;
        attribute reason : String;
    }

    item def ModelSelectionResolutionResult {
        doc /* Exactly one outcome for the correlated request. Bound supplies
               a resolved entry. Read failure supplies the observed entry
               read failure under a verified UC05, UC07 or UC08 scope. Blocker supplies the execution
               failure, including invalid selection, correlation, authority or
               provider configuration. */
        item exchange : EvidenceExchange;
        item bound : BoundModelSelection[0..1];
        item readFailure : ModelSelectionReadFailure[0..1];
        attribute blocker : String[0..1];
    }

    item def ModelEvidenceCall {
        doc /* An authorized model operation at its resolved source scope.
               Draft files and scenario inputs are present when applicable.
               For inspectDesignReview, the gateway binds the authenticated
               engineer, verified scope, entry and operation to one exchange.
               For inspectSourceGeneration, the gateway binds one exchange to
               the admitted agent invocation and its verified scope and entry. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        item planningRead : PlanningInputReadKey[0..1];
        attribute modelEntry : String;
        attribute operation : ModelEvidenceOperation;
        item draft : SourceFile[*] ordered {
            doc /* For inspectDraftEdit, this is the exact normalized
                   candidate overlay on the matching Records selection.
                   Only the authenticated Design Control agent invocation
                   may request this read-only operation. Inspection creates
                   no working draft, approval or validation registration. */
        }
        item registeredDraftValidation : UC01RegisteredDraftValidation[0..1] default = () {
            doc /* Only on the governed UC01 validate exchange after the exact
                   registration settles. The outer scope, entry and exchange
                   must match the nested registration and validation exchange.
                   The registered source is the canonical overlay. Generic draft,
                   scenarioClosure and other mode-specific payloads are absent.
                   Reject contradictions without falling back to generic validate. */
        }
        item draftReadSet : UC01DraftReadSet[0..1] default = () {
            doc /* Required for inspectDraftEdit. The gateway attaches the
                   matching Records observation to its model exchange.
                   Approved input identities constrain the candidate, but
                   the result must identify the actual independently
                   resolved input reads. Fail if a required input cannot
                   be resolved or the actual reads cannot be attested. */
        }
        item draftPredecessor : UC01WorkingDraftSource[0..1] default = () {
            doc /* For inspectDraftEdit, the independently retained source
                   of the observed working predecessor, read at the same
                   design version. Verify its complete source before
                   computing the before/after delta. Missing source blocks
                   a proposal against a known predecessor. */
        }
        item scenarioClosure : UC01ScenarioClosureRequest[0..1] default = () {
            doc /* Present only on the protected draft's validate exchange
                   when independently establishing proposed early-run terms. */
        }
        item scenario : ScenarioRequest[0..1];
        attribute preparedBindingId : String[0..1] {
            doc /* For exercise, the preparation bound to the same invocation,
                   immutable model entry, resolved scenario and ordered inputs. */
        }
        attribute featureSelection : String[0..1] {
            doc /* The feature selection for inspectFeatures. Return every
                   supported match so the workflow can detect ambiguity. */
        }
        item traceSelection : TraceEvidenceBinding[0..1] {
            doc /* Required for resolveTraceAction with actionEndpoint. */
        }
        item traceActions : TraceActionVerificationCall[0..1] {
            doc /* Required for verifyTraceActions with functionEndpoint. */
        }
        item earlySimulationLaunch : EarlySimulationRunnerLaunch[0..1] {
            doc /* Required for launchEarlySimulation after final authorization.
                   Only the gateway constructs and dispatches this operation for
                   the admitted Design Control attempt. Shared modelRequest and
                   generic forwarding cannot launch it. This field is absent on
                   other operations. */
        }
        item earlySimulationRun : UC01EarlyStart[0..1] {
            doc /* Required for observeEarlySimulation and absent on other
                   operations. Observation addresses a previously confirmed run
                   and cannot start execution. */
        }
    }

    item def ModelEvidenceResult {
        doc /* Actual resolved model evidence, diagnostics or run observations
               for the pinned scope and exact draft when applicable. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        item planningRead : PlanningInputReadReceipt[0..1];
        item registeredDraftValidation : UC01RegisteredDraftValidationEvidence[0..1] default = () {
            doc /* Only attributable evidence from the authorized registered
                   validation exchange. The response scope and exchange and
                   the exact registered source and attempt must agree.
                   Missing or mismatched evidence grants no validation credit
                   and cannot fall back to a generic result. */
        }
        attribute draftFingerprint : String[0..1];
        item affectedDraft : UC01AffectedDraft[0..1] default = () {
            doc /* Only for the matching inspectDraftEdit exchange at the
                   exact immutable base, entry and overlay. A complete
                   independent observation or a blocker is required. */
        }
        item scenarioClosure : UC01ScenarioClosureReceipt[0..1] default = () {
            doc /* A complete independent preflight on the matching protected
                   validate exchange. Absent when closure cannot be attested. */
        }
        item resolved : ResolvedSysMLModel[0..1];
        item submittedModel : SubmittedModel[0..1] {
            doc /* Read-only component evidence from inspectStructure at the
                   requested model entry and scope. A readable result supplies
                   the complete set of matching component identities. Mark a
                   category complete only when all its members are established. */
        }
        item features : FeatureEvidence[*] {
            doc /* Model-owned feature facts from inspectFeatures at the
                   requested entry and scope, with attributable evidence gaps. */
        }
        attribute featureLookupComplete : Boolean[0..1] {
            doc /* True after an exhaustive inspectFeatures lookup in the bound
                   entry. A complete empty set establishes no matching feature.
                   Two established matches establish ambiguity. An incomplete
                   lookup with fewer matches and no proof of uniqueness carries
                   a blocker. */
        }
        item designReview : DesignReviewEvidenceReceipt[0..1] {
            doc /* Present for inspectDesignReview when the adapter can
                   attest the selected inventory or an observed read failure.
                   Only entry-owned and explicitly reached model facts belong
                   in the inventory. Inability to attest the inventory or an
                   invalid expectation declaration supplies the execution
                   blocker and omits this receipt. */
        }
        item sourceGeneration : SourceGenerationReceipt[0..1] {
            doc /* For inspectSourceGeneration, echoes the qualified entry and
                   scope of the outstanding exchange. A readable empty selection
                   has zero units. Inability to attest the inventory reports a
                   provider blocker and omits the receipt. */
        }
        item sourceGenerationReadFailure : ModelSelectionReadFailure[0..1] {
            doc /* For inspectSourceGeneration only. A failure to read the
                   verified entry produces the UC05 unusable-model blocker.
                   A response carries either source facts, this observed
                   failure, or the generic execution blocker. */
        }
        item diagnostics : ModelDiagnostics[0..1];
        item scenarioPreparation : ScenarioPreparation[0..1];
        attribute scenarioExecutionStatus : ScenarioExecutionStatus[0..1] {
            doc /* Required for a valid exercise result. For exercise, the
                   blocker records the cause of a refusal or interruption. */
        }
        item observations : RunObservations[0..1];
        item traceSelection : TraceEndpointLookupResult[0..1] {
            doc /* The resolveTraceAction response for the current exchange. */
        }
        item traceActions : TraceActionVerificationResult[0..1] {
            doc /* The verifyTraceActions response for the current exchange. */
        }
        item earlySimulationStart : EarlySimulationRunnerStart[0..1] {
            doc /* Actual entry to the selected scenario on the bound model,
                   observed by the model provider during launchEarlySimulation.
                   The gateway checks the observed entry, immutable scope, exact
                   retained revision fingerprint and scenario before it accepts
                   the start. */
        }
        item earlySimulationTerminal : UC01EarlyTerminal[0..1] {
            doc /* Attributable terminal evidence from observeEarlySimulation. */
        }
        attribute blocker : String[0..1];
    }


    calc def CanDispatchProtectedScenarioPreflight {
        doc /* The gateway forwards this optional validate work only from
               the actual protected Design Control review route. */
        in ref submitted : ModelEvidenceCall;
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        return attribute allowed : Boolean =
            IsProtectedScenarioReviewRoute(route, designControlConnection, caller) and
            submitted.operation == ModelEvidenceOperation::validate and
            submitted.scenarioClosure->notEmpty() and submitted.exchange->notEmpty() and
            submitted.scope.projectId == caller.projectId and
            submitted.scope.projectId == submitted.scenarioClosure.proposed.base.scope.projectId and
            submitted.scope.snapshotId == submitted.scenarioClosure.proposed.base.scope.snapshotId and
            submitted.modelEntry == submitted.scenarioClosure.proposed.base.modelEntry;
    }

    calc def BindReviewedScenarioPreflight {
        doc /* Bind only a complete ModelAdapter receipt of the corresponding
               authorized protected validation exchange. */
        in ref submitted : ModelEvidenceCall;
        in ref returned : ModelEvidenceResult;
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        return ref verified : UC01VerifiedEarlyScenario[0..1] =
            if CanDispatchProtectedScenarioPreflight(submitted, route, designControlConnection, caller) and
                not returned.blocker->notEmpty()
            ? BindVerifiedScenarioClosure(submitted.scenarioClosure, submitted.exchange, returned.exchange,
                returned.scope, returned.scenarioClosure) else ();
    }

    port def ModelEvidencePort {
        doc /* Provider view of authorized model loading, checking and exercise. */
        in item resolveSelection : ModelSelectionResolutionCall[0..1];
        in item resolveExerciseModel : ScenarioModelResolutionCall[0..1];
        out item resolvedSelection : ModelSelectionResolutionResult[0..1];
        in item request : ModelEvidenceCall;
        out item result : ModelEvidenceResult;
    }
}
