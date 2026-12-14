package SysengUC10Assessment {
    private import ScalarValues::*;
    private import SysengUC10Evidence::*;
    private import SysengUC10Attempt::*;

    action def AssessExecution {
        doc /* Collect the actual end of the started check and apply the selected
               criteria to its observations, regardless of how it ended. */
        in attribute criteria : String;
        in item runner : RunnerEvidence;
        out item ended : EndedExecution;
        out attribute determination : VerificationVerdict;
        out attribute reason : String[0..1];
        first start;
        then action collect { assign ended := runner.ended; }
        then action assess {
            in attribute selectedCriteria : String = criteria;
            in item execution : EndedExecution = ended;
            assign determination := runner.determination;
            assign reason := runner.reason;
        }
        then done;
    }
}
