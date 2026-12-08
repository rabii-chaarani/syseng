package SysengModelEvidenceInterface {
    private import ScalarValues::String;
    private import ScalarValues::Boolean;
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

    private import SysengUC02PlanningInputReads::*;

    enum def ModelEvidenceOperation {
        doc /* Operations of the pinned model provider. */
        enum load;
        enum validate;
        enum exercise;
        enum inspectStructure;
        enum inspectFeatures;
        enum inspectDesignReview;
        enum prepareExercise;
        enum resolveTraceAction;
        enum verifyTraceActions;
    }

    item def ModelSelectionResolutionCall {
        doc /* An admitted model selection forwarded by the gateway under the
               authenticated caller's project. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute snapshotKey : String;
        attribute modelEntry : String;
        attribute operation : ModelEvidenceOperation[0..1] {
            doc /* Present as inspectDesignReview for UC07, whose selection
                   can return a distinguished observed read failure. */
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
               read failure under a verified UC07 or UC08 scope. Blocker supplies the execution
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
               engineer, verified scope, entry and operation to one exchange. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        item planningRead : PlanningInputReadKey[0..1];
        attribute modelEntry : String;
        attribute operation : ModelEvidenceOperation;
        item draft : SourceFile[*] ordered;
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
    }

    item def ModelEvidenceResult {
        doc /* Actual resolved model evidence, diagnostics or run observations
               for the pinned scope and exact draft when applicable. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        item planningRead : PlanningInputReadReceipt[0..1];
        attribute draftFingerprint : String[0..1];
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
        attribute blocker : String[0..1];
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
