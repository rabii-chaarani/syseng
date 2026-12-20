package SysengUC03VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC03VerificationObservation::ObserveSubmission;
    private import SysengUC03VerificationExamples::*;
    private import SysengUC03VerificationExecutionComparison::RepliesMatch;

    abstract analysis def ExerciseWorkflow {
        doc /* Observe structure membership and failure details for the current submission. */
        subject system : Syseng;
        in item example : VerificationExample;
        out item observedReply : ReplyObservation;
        out attribute observedStructure : Boolean;
        out attribute observedCategories : String[*];
        out attribute observedModules : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action observe : ObserveSubmission { in item :>> example = ExerciseWorkflow::example; }
        then action capture {
            assign observedReply := observe.observedReply;
            assign observedStructure := observedReply.hasStructure;
            assign observedCategories := observedReply.categories;
            assign observedModules := observedReply.modules;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if RepliesMatch(observedReply, example.expected)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
