package SysengUC01DesignVerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::notEmpty;
    private import SysengSystem::Syseng;
    private import SysengUC01Workflow::*;
    private import VerificationCases::VerdictKind;
    private import SysengUC01DesignVerificationExecutionObservations::DesignExample;
    private import SysengUC01DesignVerificationExecutionStage::MatchesStage;
    private import SysengUC01DesignVerificationExecutionReassessment::MatchesReassessment;
    private import SysengUC01DesignVerificationExecutionReview::MatchesReview;
    private import SysengUC01DesignVerificationExecutionFinal::MatchesFinal;

    abstract analysis def ExerciseDesign {
        doc /* Run the approved design workflow and observe the evidence selected for this case. */
        subject system : Syseng;
        in item example : DesignExample;
        out item observed : UC01DesignResult;
        out attribute decision : UC01Outcome;
        out attribute reason : String;
        out attribute matched : Boolean;
        objective { doc /* Verify the current modeled transcript and evidence. */ }

        first start;
        then action design : DesignNewSystemWorkflow { in item :>> request = example.request; }
        then action observe {
            assign observed := design.designResult;
            assign decision := observed.outcome;
            assign reason := observed.reason;
            assign matched := MatchesStage(observed, example.expected.stage)
                and MatchesReassessment(observed, example.expected.reassessment)
                and MatchesReview(observed, example.expected.review)
                and MatchesFinal(observed, example.expected.final);
        }
        then done;
        return verdict : VerdictKind =
            if not observed->notEmpty() ? VerdictKind::inconclusive
            else if matched ? VerdictKind::pass else VerdictKind::fail;
    }
}
