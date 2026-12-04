package SysengUC09TraceCorrespondenceInterface {
    private import ScalarValues::String;
    private import SysengUC09TraceSelectionInterface::TraceEvidenceBinding;

    item def TraceRepositoryLinkCall {
        doc /* A request for directed candidates from RepositoryAdapter for
               the original, proven unique endpoint under these exact pins.
               The endpoint kind determines which end must match. */
        item pinnedSelection : TraceEvidenceBinding;
        attribute endpointId : String;
    }

    item def TraceLinkCandidate {
        doc /* A function-to-action relation with an independently verified
               function and repository evidence for the exact action ID.
               The action must also be established by ModelAdapter in the
               bound model entry before the relation qualifies. */
        attribute functionId : String;
        attribute actionId : String;
    }

    item def TraceRepositoryLinkResult {
        doc /* Only candidates supported by the bound repository snapshot
               and independently matched graph generation. Each pair
               concerns the original resolved endpoint and exact model
               entry. Unavailable counterpart facts can leave the subset
               empty or partial. */
        item forEndpoint : TraceRepositoryLinkCall;
        item links : TraceLinkCandidate[*];
    }

    item def TraceActionVerificationCall {
        doc /* For a selected function, asks ModelAdapter to confirm the exact
               proposed model action IDs in the bound model entry. */
        item forEndpoint : TraceRepositoryLinkCall;
        attribute proposedActionIds : String[*];
    }

    item def TraceActionVerificationResult {
        doc /* ModelAdapter echoes the exact request and supplies only the
               subset of proposed IDs it independently verifies as actions
               in the same bound entry. Code Evidence can keep verified
               pairs when other counterpart facts are unavailable. */
        item forActions : TraceActionVerificationCall;
        attribute verifiedActionIds : String[*];
    }
}
