package SysengUC11VerificationExamples {
    private import ScalarValues::*;
    private import SysengUC11Evidence::ChangeEvidence;

    item def ReplyObservation {
        doc /* Fields used for observed and independently expected replies. */
        attribute updateIds : String[*];
        attribute runIds : String[*];
        attribute updates : String[*];
        attribute runs : String[*];
        attribute unresolved : String[*];
        attribute updateGaps : String[*];
        attribute runGaps : String[*];
        attribute emptyUpdates : String[*];
        attribute emptyRuns : String[*];
        attribute partialUpdates : Boolean;
        attribute partialRuns : Boolean;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item repositoryState : ChangeEvidence;
        attribute changedPaths : String[*];
        item expected : ReplyObservation;
    }
}
