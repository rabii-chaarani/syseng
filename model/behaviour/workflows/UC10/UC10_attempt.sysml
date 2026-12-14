package SysengUC10Attempt {
    private import ScalarValues::*;
    private import SysengUC10Evidence::*;

    item def ResolutionEvidence {
        doc /* Resolver response for a behaviour and case in this invocation's build
               context. Missing prerequisites yield a cause and no target. */
        attribute behaviour : String;
        attribute caseId : String;
        item target : VerificationTarget[0..1];
        attribute cause : String[0..1];
        attribute observations : String[*] ordered nonunique;
    }

    item def RunnerEvidence {
        doc /* Boundary responses for this single launch attempt. The start action
               consumes the launch response. After start the collect action consumes
               the normal or early ending. The assessment is the selected criteria's
               judgment on those observations. */
        attribute launchCause : String[0..1];
        attribute launchObservations : String[*] ordered nonunique;
        item ended : EndedExecution[0..1];
        attribute determination : VerificationVerdict[0..1];
        attribute reason : String[0..1];
    }
}
