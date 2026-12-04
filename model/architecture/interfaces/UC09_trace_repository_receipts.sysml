package SysengUC09TraceRepositoryReceipts {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengRepositoryEvidenceInterface::*;
    private import SysengUC09TraceEvidence::EndpointKind;
    private import SysengUC09TraceSelectionInterface::*;
    private import SysengUC09TraceCorrespondenceInterface::*;
    private import SysengUC09TraceReceiptChecks::*;
    private import SysengWorkflowContracts::EvidenceExchange;

    calc def MatchesTraceRepositoryEnvelope {
        doc /* IDs and inner echoes correlate a receipt. The top-level graph
               generation records the independent repository observation. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item traceBinding : TraceEvidenceBinding;
        in item response : RepositoryEvidenceResult;
        return attribute matches : Boolean =
            MatchesCurrentTraceExchange(exchange, response.exchange, outstanding) and
            MatchesEvidenceScope(traceBinding.repository, response.scope) and
            TraceGraphReceiptIsWellFormed(traceBinding.graph) and
            traceBinding.graph.generation->size() == response.graphGeneration->size() and
            traceBinding.graph.generation->forAll {
                in generation : String;
                response.graphGeneration->includes(generation)
            } and
            response.matchedModel->isEmpty() and response.matchedFeatureKey->isEmpty() and
            response.features->isEmpty() and response.links->isEmpty() and
            response.change->isEmpty() and response.dependencies->isEmpty() and
            response.editTargets->isEmpty() and response.examination->isEmpty() and
            response.gaps->isEmpty();
    }

    calc def AcceptsTraceFunctionLookup {
        doc /* Require the function lookup variant. A verified unavailable
               graph supplies only an empty, incomplete lookup. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item expected : TraceEvidenceBinding;
        in item response : RepositoryEvidenceResult;
        return attribute accepted : Boolean =
            expected.endpointKind == EndpointKind::functionEndpoint and
            MatchesTraceRepositoryEnvelope(exchange, outstanding, expected, response) and
            response.traceLinks->isEmpty() and
            response.traceSelection->exists {
                in observed : TraceEndpointLookupResult;
                MatchesTraceLookupReceipt(expected, observed) and
                (not expected.graph.unavailable->includes(true) or
                    (observed.establishedEndpointIds->isEmpty() and not observed.complete and
                        observed.uniqueEndpointId->isEmpty() and observed.outsideScope->isEmpty()))
            };
    }

    calc def AcceptsTraceRepositoryLinks {
        doc /* Require the link variant with the original endpoint on the
               requested side. A verified unavailable graph supplies no links. */
        in item exchange : EvidenceExchange;
        in attribute outstanding : Boolean;
        in item expected : TraceRepositoryLinkCall;
        in item response : RepositoryEvidenceResult;
        return attribute accepted : Boolean =
            MatchesTraceRepositoryEnvelope(exchange, outstanding, expected.pinnedSelection, response) and
            response.traceSelection->isEmpty() and
            response.traceLinks->exists {
                in observed : TraceRepositoryLinkResult;
                MatchesTraceLinkRequest(expected, observed.forEndpoint) and
                (not expected.pinnedSelection.graph.unavailable->includes(true) or observed.links->isEmpty()) and
                observed.links->forAll {
                    in link : TraceLinkCandidate;
                    link.functionId != "" and link.actionId != "" and
                    ((expected.pinnedSelection.endpointKind == EndpointKind::functionEndpoint and
                        link.functionId == expected.endpointId) or
                    (expected.pinnedSelection.endpointKind == EndpointKind::actionEndpoint and
                        link.actionId == expected.endpointId))
                }
            };
    }
}
