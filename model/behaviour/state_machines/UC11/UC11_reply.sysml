package SysengUC11Reply {
    private import ScalarValues::*;
    private import SysengUC11Evidence::*;

    item def SelectionReply {
        doc /* The nine outputs of one completed test-selection invocation. */
        ref testsToUpdate : SelectedTest[*];
        ref testsToRun : SelectedTest[*];
        ref unresolvedPaths : ResolutionGap[*];
        ref updateEvidenceGaps : PathTestEvidence[*];
        ref runEvidenceGaps : PathTestEvidence[*];
        attribute establishedEmptyUpdates : String[*];
        attribute establishedEmptyRuns : String[*];
        attribute updatesIncomplete : Boolean;
        attribute runsIncomplete : Boolean;
    }
}
