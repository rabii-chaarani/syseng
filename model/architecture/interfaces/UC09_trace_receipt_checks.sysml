package SysengUC09TraceReceiptChecks {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC09TraceSelectionInterface::*;
    private import SysengUC09TraceCorrespondenceInterface::TraceRepositoryLinkCall;
    private import SysengWorkflowContracts::EvidenceExchange;

    calc def MatchesTraceEvidenceBinding {
        doc /* Compare every echoed selection and graph disposition field. */
        in item expected : TraceEvidenceBinding;
        in item observed : TraceEvidenceBinding;
        return attribute matches : Boolean =
            expected.endpointKind == observed.endpointKind and
            expected.selectionKey == observed.selectionKey and
            expected.model.modelEntry == observed.model.modelEntry and
            expected.model.scope.projectId == observed.model.scope.projectId and
            expected.model.scope.snapshotId == observed.model.scope.snapshotId and
            expected.repository.projectId == observed.repository.projectId and
            expected.repository.snapshotId == observed.repository.snapshotId and
            expected.graph.unavailable->size() == observed.graph.unavailable->size() and
            expected.graph.unavailable->forAll {
                in unavailable : Boolean;
                observed.graph.unavailable->includes(unavailable)
            } and
            expected.graph.generation->size() == observed.graph.generation->size() and
            expected.graph.generation->forAll {
                in generation : String;
                observed.graph.generation->includes(generation)
            };
    }

    calc def MatchesCurrentTraceExchange {
        doc /* The gateway checks a response while its request is outstanding.
               Consumption or cancellation makes the exchange ineligible.
               Provider, operation and response variant checks also apply. */
        in item expected : EvidenceExchange;
        in item observed : EvidenceExchange[0..1];
        in attribute outstanding : Boolean;
        return attribute matches : Boolean =
            outstanding and observed->exists {
                in response : EvidenceExchange;
                expected.invocationId == response.invocationId and
                expected.requestId == response.requestId
            };
    }

    calc def TraceGraphReceiptIsWellFormed {
        doc /* Require a nonempty generation or explicit verified
               unavailability, with no generation in the latter case. */
        in item receipt : TraceRepositoryGraphSelection;
        return attribute valid : Boolean =
            if receipt.unavailable->includes(true) ? receipt.generation->isEmpty()
            else receipt.generation->exists { in generation : String; generation != "" };
    }

    calc def TraceLookupProofIsConsistent {
        doc /* A supplied uniqueness proof agrees with every established
               observation, even after a complete lookup. */
        in item receipt : TraceEndpointLookupResult;
        return attribute consistent : Boolean = receipt.uniqueEndpointId->forAll {
            in proved : String;
            not receipt.establishedEndpointIds->isEmpty() and
            receipt.establishedEndpointIds->forAll { in observed : String; observed == proved }
        };
    }

    calc def ProvenTraceEndpoint {
        doc /* Obtain the sole established identity from a well-formed,
               matched lookup receipt. Repeated observations agree on
               the identity. Completeness or direct proof is required. */
        in item receipt : TraceEndpointLookupResult;
        return attribute endpointId : String[0..1] =
            if receipt.establishedEndpointIds->isEmpty() ? ()
            else if receipt.establishedEndpointIds->forAll {
                in identity : String;
                identity == receipt.establishedEndpointIds#(1)
            } and receipt.establishedEndpointIds#(1) != "" and TraceLookupProofIsConsistent(receipt) and
                (receipt.complete or
                receipt.uniqueEndpointId->includes(receipt.establishedEndpointIds#(1))) ?
                    receipt.establishedEndpointIds#(1)
            else ();
    }

    calc def TraceProofNamesEndpoint {
        doc /* Confirm the affirmative proof belongs to the unique endpoint.
               The provider verifies the named scope evidence in the exact
               pinned scope before issuing the proof. */
        in item proof : TraceOutsideScopeProof[0..1];
        in attribute endpointId : String;
        return attribute matches : Boolean = proof->exists {
            in finding : TraceOutsideScopeProof;
            finding.endpointId == endpointId and finding.scopeEvidenceId != ""
        };
    }

    calc def MatchesTraceLookupReceipt {
        doc /* Check the selection echo and proof consistency before
               projecting known, ambiguous or unavailable facts. */
        in item expected : TraceEvidenceBinding;
        in item observed : TraceEndpointLookupResult;
        return attribute matches : Boolean =
            MatchesTraceEvidenceBinding(expected, observed.pinnedSelection) and
            observed.establishedEndpointIds->forAll { in identity : String; identity != "" } and
            TraceLookupProofIsConsistent(observed) and
            (observed.outsideScope->isEmpty() or ProvenTraceEndpoint(observed)->exists {
                in endpointId : String;
                TraceProofNamesEndpoint(observed.outsideScope, endpointId)
            });
    }

    calc def MatchesTraceLinkRequest {
        doc /* Bind the response to the original resolved endpoint and
               selection, including the exact graph disposition. */
        in item expected : TraceRepositoryLinkCall;
        in item observed : TraceRepositoryLinkCall;
        return attribute matches : Boolean =
            expected.endpointId != "" and expected.endpointId == observed.endpointId and
            MatchesTraceEvidenceBinding(expected.pinnedSelection, observed.pinnedSelection);
    }
}
