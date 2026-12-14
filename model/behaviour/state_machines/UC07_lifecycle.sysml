package SysengUC07Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC07Workflow::*;

    item def CompletedReview {
        doc /* The four outputs of one completed review of the bound selection. */
        ref item material : ReviewMaterial[0..1];
        attribute missingDesign : String[*];
        attribute missingLinks : String[*];
        attribute blocker : String[0..1];
    }

    state def ReviewInvocation {
        doc /* Each standalone start creates a fresh invocation bound to its
               selected evidence. Its terminal state retains the completed reply. */
        ref item boundSelection : SelectedModelEvidence;
        ref item reply : CompletedReview[0..1];

        entry; then reviewing;
        state reviewing {
            entry action evaluate {
                first start;
                then action run : ReviewExistingDesignWorkflow {
                    in item :>> selected = boundSelection;
                }
                then action retainReply {
                    assign reply := new CompletedReview(material = run.material,
                        missingDesign = run.missingDesign, missingLinks = run.missingLinks,
                        blocker = run.blocker);
                }
                then done;
            }
        }

        transition present first reviewing
            if reply.material->notEmpty() and reply.blocker->isEmpty()
            then reviewPresented;
        transition blockReview first reviewing
            if reply.material->isEmpty() and reply.blocker->notEmpty() and
                reply.missingDesign->isEmpty() and reply.missingLinks->isEmpty()
            then blockerReported;
        state reviewPresented;
        state blockerReported;
    }

    dependency from ReviewInvocation::present to
        SysengUC07Verification::VerifyStandaloneDesignReviewMaterial,
        SysengUC07Verification::VerifyDesignReviewBlockersAndGaps;
    dependency from ReviewInvocation::blockReview to
        SysengUC07Verification::VerifyDesignReviewBlockersAndGaps;
}
