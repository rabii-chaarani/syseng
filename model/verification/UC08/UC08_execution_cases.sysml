package SysengUC08VerificationExecutionCases {
    private import SysengUC08VerificationExecution::ExerciseWorkflow;

    analysis def CheckStandaloneScenarioExecution :> ExerciseWorkflow {
        doc /* Verify completed modeled replies include the ordered scenario evidence. */
    }
    dependency modeledVerification01 from SysengUC08Verification::VerifyStandaloneScenarioExecution
        to CheckStandaloneScenarioExecution;

    analysis def CheckScenarioExecutionStartBlockers :> ExerciseWorkflow {
        doc /* Verify each pre-run blocker and absence of simulator dispatch. */
    }
    dependency modeledVerification02 from SysengUC08Verification::VerifyScenarioExecutionStartBlockers
        to CheckScenarioExecutionStartBlockers;

    analysis def CheckInterruptedScenarioEvidence :> ExerciseWorkflow {
        doc /* Verify interruption replies keep the attributed evidence. */
    }
    dependency modeledVerification03 from SysengUC08Verification::VerifyInterruptedScenarioEvidence
        to CheckInterruptedScenarioEvidence;
}
