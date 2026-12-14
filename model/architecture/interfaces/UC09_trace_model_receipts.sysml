package SysengUC09TraceModelReceipts {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengModelEvidenceInterface::ModelEvidenceResult;
    private import SysengRepositoryEvidenceInterface::MatchesEvidenceScope;
    private import SysengUC09TraceEvidence::EndpointKind;
    private import SysengUC09TraceSelectionInterface::*;
    private import SysengUC09TraceCorrespondenceInterface::*;
    private import SysengUC09TraceReceiptChecks::*;
    private import SysengWorkflowContracts::EvidenceExchange;

    calc def MatchesTraceModelEnvelope {
        doc /* Match the current exchange and independently observed model
               scope. Other model operations have their own payload fields. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item traceBinding : TraceEvidenceBinding;
        in item response : ModelEvidenceResult;
        return attribute matches : Boolean =
            MatchesCurrentTraceExchange(exchange, response.exchange, outstanding) and
            MatchesEvidenceScope(traceBinding.model.scope, response.scope) and
            TraceGraphReceiptIsWellFormed(traceBinding.graph) and
            response.draftFingerprint->isEmpty() and response.resolved->isEmpty() and
            response.submittedModel->isEmpty() and response.features->isEmpty() and
            response.featureLookupComplete->isEmpty() and response.designReview->isEmpty() and
            response.diagnostics->isEmpty() and response.scenarioPreparation->isEmpty() and
            response.scenarioExecutionStatus->isEmpty() and response.observations->isEmpty() and
            response.blocker->isEmpty();
    }

    calc def AcceptsTraceActionLookup {
        doc /* Accept the action lookup variant with the exact selection and
               consistent endpoint and scope evidence. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item expected : TraceEvidenceBinding;
        in item response : ModelEvidenceResult;
        return attribute accepted : Boolean =
            expected.endpointKind == EndpointKind::actionEndpoint and
            MatchesTraceModelEnvelope(exchange, outstanding, expected, response) and
            response.traceActions->isEmpty() and
            response.traceSelection->exists {
                in observed : TraceEndpointLookupResult;
                MatchesTraceLookupReceipt(expected, observed)
            };
    }

    calc def AcceptsTraceActionVerification {
        doc /* Accept only a verification variant that echoes the proposed
               set and verifies a subset of those exact action IDs. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item expected : TraceActionVerificationCall;
        in item response : ModelEvidenceResult;
        return attribute accepted : Boolean =
            expected.forEndpoint.pinnedSelection.endpointKind == EndpointKind::functionEndpoint and
            MatchesTraceModelEnvelope(exchange, outstanding, expected.forEndpoint.pinnedSelection, response) and
            response.traceSelection->isEmpty() and
            response.traceActions->exists {
                in observed : TraceActionVerificationResult;
                MatchesTraceLinkRequest(expected.forEndpoint, observed.forActions.forEndpoint) and
                expected.proposedActionIds->forAll {
                    in proposed : String;
                    observed.forActions.proposedActionIds->includes(proposed)
                } and observed.forActions.proposedActionIds->forAll {
                    in echoed : String;
                    expected.proposedActionIds->includes(echoed)
                } and observed.verifiedActionIds->forAll {
                    in verified : String;
                    expected.proposedActionIds->includes(verified)
                }
            };
    }
}
