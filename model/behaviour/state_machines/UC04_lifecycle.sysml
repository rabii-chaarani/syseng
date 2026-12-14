package SysengUC04Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC04Workflow::*;

    state def UC04InvocationLifecycle {
        doc /* One instance starts with a bound submission, including when the agent
               submits a correction. Both terminal states retain the workflow reply. */
        ref item submission : ScaffoldSubmission;
        ref item scaffold : RepositoryScaffold[0..1];
        attribute blocker : String[0..1];

        entry; then executing;
        state executing {
            entry action evaluate {
                first start;
                then action run : GenerateRepositoryScaffoldWorkflow {
                    in item :>> submitted = submission;
                }
                then action retainReply {
                    assign scaffold := run.scaffold;
                    assign blocker := run.blocker;
                }
                then done;
            }
        }
        transition succeed first executing
            if scaffold->notEmpty() and blocker->isEmpty() then scaffoldReturned;
        transition blockGeneration first executing
            if scaffold->isEmpty() and blocker->notEmpty() then generationBlocked;
        state scaffoldReturned;
        state generationBlocked;
    }

    dependency from UC04InvocationLifecycle::succeed
        to SysengUC04Verification::VerifyScaffoldDerivedFromModelledComponents,
           SysengUC04Verification::VerifyScaffoldGenerationBlockers;
    dependency from UC04InvocationLifecycle::blockGeneration
        to SysengUC04Verification::VerifyScaffoldGenerationBlockers;
}
