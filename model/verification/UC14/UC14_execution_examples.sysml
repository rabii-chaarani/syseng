package SysengUC14VerificationExamples {
    private import ScalarValues::*;
    private import SysengUC14Examination::Examination;
    private import SysengUC14Validation::Submission;

    item def ReplyObservation {
        doc /* Fields used for observed and independently expected replies. */
        attribute hasEvidence : Boolean;
        attribute revision : String[*];
        attribute scopeName : String[*];
        attribute citations : String[*];
        attribute gaps : String[*];
        attribute reasons : String[*];
        attribute receiptCount : Integer;
        attribute drafts : String[*] ordered nonunique;
        attribute statuses : String[*] ordered nonunique;
        attribute findings : String[*] ordered nonunique;
        attribute blockers : String[*] ordered nonunique;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item examination : Examination;
        item submissions : Submission[*] ordered;
        item expected : ReplyObservation;
    }
}
