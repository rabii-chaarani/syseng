package SysengUC07VerificationExamples {
    private import ScalarValues::*;
    private import SysengUC07Workflow::SelectedModelEvidence;

    item def ReplyObservation {
        doc /* Fields used for observed and independently expected replies. */
        attribute hasReview : Boolean;
        attribute architecture : String[*];
        attribute interfaces : String[*];
        attribute needs : String[*];
        attribute requirements : String[*];
        attribute constraints : String[*];
        attribute establishedLinks : String[*];
        attribute reason : String[*];
        attribute designGaps : String[*];
        attribute linkGaps : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item selected : SelectedModelEvidence;
        item expected : ReplyObservation;
    }
}
