package SysengUC01ScenarioTerms {
    private import ScalarValues::String;
    private import SysengDesignTypes::SimulationRequest;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::BoundModelSelection;

    item def UC01EarlyScenarioTerms {
        doc /* Terms shown to the engineer alongside the exact-draft offer. The immutable
               base identifies a scoped model entry. The overlay identifies the exact
               materialized draft contribution; the closure identifies the complete
               executable source and dependency set assembled from that base and overlay.
               The scenario name is the canonical qualified name. Bound inputs have a
               canonical representation, including an explicit empty set when applicable.
               Expected behaviour is an independently specified observation to compare
               with a later run. */
        item base : BoundModelSelection;
        attribute overlaySnapshotId : String;
        attribute closureFingerprint : String;
        item request : SimulationRequest;
        attribute boundInputs : String;
        attribute expectedBehaviour : String;
    }

    item def UC01EarlyScenarioProposal {
        doc /* Design Control's offer of resolved scenario terms to the engineer
               authenticated for this project on the protected review channel. */
        item reviewer : AuthenticatedCaller;
        item terms : UC01EarlyScenarioTerms;
    }
}
