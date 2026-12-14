package SysengUC13VerificationExecutionCases {
    private import SysengUC13VerificationExecution::ExerciseWorkflow;

    analysis def CheckExactEditTargetsBeforeSourceAccess :> ExerciseWorkflow {
        doc /* Observe scoped target identities, locations, relevance and gaps before source access. */
    }
    dependency modeledVerification01 from SysengUC13Verification::VerifyExactEditTargetsBeforeSourceAccess
        to CheckExactEditTargetsBeforeSourceAccess;

    analysis def CheckIncompleteEditTargetsBeforeSourceAccess :> ExerciseWorkflow {
        doc /* Observe scoped target identities, locations, relevance and gaps before source access. */
    }
    dependency modeledVerification02 from SysengUC13Verification::VerifyIncompleteEditTargetsBeforeSourceAccess
        to CheckIncompleteEditTargetsBeforeSourceAccess;
}
