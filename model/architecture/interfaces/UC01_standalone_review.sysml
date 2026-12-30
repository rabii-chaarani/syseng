package SysengUC01StandaloneReviewInterface {
    private import ScalarValues::String;
    private import SysengUC01StandaloneAgreement::ScenarioTerms;
    private import SysengUC01StandaloneReview::ReviewDisposition;

    enum def ReviewOperation {
        doc /* Separate operations on the signed engineer channel. */
        enum selectScenario;
        enum agree;
        enum decline;
        enum readDisposition;
    }

    item def ProtectedScenarioRequest {
        doc /* A selection proposes an independently specified expectation.
               Agreement must echo the exact terms and current review identity.
               The authenticated caller is supplied by the transport. */
        attribute operation : ReviewOperation;
        attribute reviewId : String;
        item terms : ScenarioTerms;
    }

    item def ProtectedScenarioReceipt {
        doc /* Return the reviewed terms and authoritative outcome to the
               engineer. A lost response requires a read before another vote.
               The agent receives only outstanding or ready status. */
        attribute reviewId : String;
        item terms : ScenarioTerms;
        attribute disposition : ReviewDisposition;
    }

    dependency protectedExchange from ProtectedScenarioRequest, ProtectedScenarioReceipt
        to SysengUC01ReviewInterface::EngineerReviewPort;
    dependency protectedLifecycle from ProtectedScenarioRequest
        to SysengUC01StandaloneReview::StandaloneSelection;
}
