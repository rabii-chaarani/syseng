package SysengUC07ReviewEvidenceInterface {
    private import ScalarValues::String;
    private import SysengUC07Workflow::SelectedModelEvidence;

    metadata def ReviewExpectations {
        doc /* Optional explicit expectations for one selected review root.
               A root declared in the selected entry directly owns at most one
               usage and must be its sole annotation target. Supply both
               attributes as literal strings or explicit empty collections.
               Design identifiers use qualified names. Link identifiers use
               the directed pair of qualified names rendered as design ->
               criterion. Expectations can name absent elements or links and
               do not extend source scope. */
        attribute expectedDesign : String[*] ordered;
        attribute expectedLinks : String[*] ordered;
    }

    item def DesignReviewEvidenceReceipt {
        doc /* ModelAdapter's selected-entry evidence for UC07. The outer
               result supplies the verified scope and exchange. The adapter
               independently verifies and returns the canonical entry. A
               readable selection supplies established material and supported
               expectations. An observed selected-model read failure supplies
               the read blocker and empty material. */
        attribute modelEntry : String;
        item selected : SelectedModelEvidence;
    }
}
