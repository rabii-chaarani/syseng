package SysengRepositoryEvidenceInterface {
    private import SysengUC05SourceEvidenceInterface::GoModuleObservation;
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengUC06Evidence::FeatureEvidence;
    private import SysengUC09TraceEvidence::RealisationEvidence;
    private import SysengUC09TraceSelectionInterface::*;
    private import SysengUC09TraceCorrespondenceInterface::*;
    private import SysengUC11Evidence::ChangeEvidence;
    private import SysengUC12Evidence::RepositoryEvidence;
    private import SysengUC12RepositoryComparison::ImpactRepositoryRequest;
    private import SysengUC12RepositoryComparison::ImpactRepositoryReply;
    private import SysengUC13Evidence::EditEvidence;
    private import SysengUC14Examination::Examination;

    item def RepositorySelectionResolutionCall {
        doc /* An admitted repository selection forwarded by the gateway under
               the authenticated caller's project. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute snapshotKey : String;
        attribute bindTraceGraph : Boolean[0..1] {
            doc /* True for UC09. Resolve the graph generation independently
                   for the verified repository snapshot before evidence lookup. */
        }
    }

    item def RepositorySelectionResolutionResult {
        doc /* RepositoryAdapter's resolution to an immutable repository
               scope, or a blocker for the requested selection. */
        item exchange : EvidenceExchange;
        item scope : EvidenceScope[0..1];
        item traceGraph : TraceRepositoryGraphSelection[0..1] {
            doc /* Required with a verified scope when bindTraceGraph is
                   true. A blocker omits the verified scope and receipt. */
        }
        attribute blocker : String[0..1];
    }

    item def RepositoryEvidenceCall {
        doc /* Requests evidence for an authorized use case and a pinned
               repository scope. The selection narrows the evidence requested. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        attribute useCaseId : String;
        attribute selection : String[*];
        item uc12 : ImpactRepositoryRequest[0..1] {
            doc /* Operation for the enriched UC12 route. The head scope and
                   exchange are carried by this call. */
        }
        item relatedModel : BoundModelSelection[0..1] {
            doc /* For UC06, the independently resolved model entry whose
                   feature evidence the requested implementation links concern.
                   For UC05 Go module evidence, this binds the model to the
                   same independently verified project and snapshot. */
        }
        attribute goPackageDirectory : String[0..1] {
            doc /* For UC05 only, the package directory established by the
                   approved generation layout for the qualified output.
                   RepositoryAdapter searches its ancestor directories within
                   the verified snapshot. The nearest manifest establishes
                   the root. An invalid nearest manifest supplies a gap. */
        }
        item traceSelection : TraceEvidenceBinding[0..1] {
            doc /* For UC09 only. Establishes the selected function identity
                   with functionEndpoint and the bound graph generation. */
        }
        item traceLinks : TraceRepositoryLinkCall[0..1] {
            doc /* For UC09 only. Looks up candidate correspondences of a
                   proven unique function or action with the bound graph. */
        }
    }

    item def RepositoryEvidenceResult {
        doc /* The observed snapshot and graph generation with supported
               evidence for the operation. Generic operations can report
               stale evidence as a gap. UC09 rejects a wrong envelope.
               A current UC09 receipt describes unavailable facts within
               its expected typed result. */
        item scope : EvidenceScope;
        item exchange : EvidenceExchange[0..1];
        item matchedModel : BoundModelSelection[0..1] {
            doc /* For UC06, present when the implementation links are
                   independently established for this exact model entry and scope. */
        }
        attribute matchedFeatureKey : String[0..1] {
            doc /* For UC06, the canonical selected feature identity for the
                   independently established action-to-function links. */
        }
        attribute graphGeneration : String[0..1] {
            doc /* On a UC09 function or link lookup, the actual observed
                   nonempty generation must match the independent pin even
                   when the result is empty. When the verified receipt
                   explicitly says unavailable, this observation and all
                   graph facts are absent. */
        }
        item features : FeatureEvidence[*];
        item links : RealisationEvidence[*];
        item change : ChangeEvidence[0..1];
        item dependencies : RepositoryEvidence[0..1];
        item uc12 : ImpactRepositoryReply[0..1] {
            doc /* Reply for the enriched UC12 route. The head scope, graph,
                   dependencies, gaps and exchange are carried by this result. */
        }
        item editTargets : EditEvidence[*];
        item examination : Examination[0..1];
        item traceSelection : TraceEndpointLookupResult[0..1] {
            doc /* The UC09 function lookup response for the current exchange. */
        }
        item traceLinks : TraceRepositoryLinkResult[0..1] {
            doc /* The UC09 candidate correspondence response for the
                   current exchange. */
        }
        item goModule : GoModuleObservation[0..1] {
            doc /* For the correlated UC05 module exchange, either the module
                   declaration for the requested package directory or an
                   observed gap in the verified snapshot. An execution or
                   authority failure omits this receipt. */
        }
        attribute gaps : String[*];
    }

    calc def MatchesEvidenceScope {
        doc /* Binds observations to the requested project and immutable
               snapshot. An unavailable or different scope cannot qualify. */
        in item requested : EvidenceScope;
        in item observed : EvidenceScope[0..1];
        return attribute matches : Boolean = observed->exists {
            in evidence : EvidenceScope;
            requested.projectId == evidence.projectId and requested.snapshotId == evidence.snapshotId
        };
    }

    port def RepositoryEvidencePort {
        doc /* Provider view of read-only repository and graph evidence. */
        in item resolveSelection : RepositorySelectionResolutionCall[0..1];
        out item resolvedSelection : RepositorySelectionResolutionResult[0..1];
        in item request : RepositoryEvidenceCall;
        out item result : RepositoryEvidenceResult;
    }
}
