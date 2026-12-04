package SysengUC12Lifecycle {
    private import SequenceFunctions::*;
    private import SysengUC12Evidence::*;
    private import SysengUC12Assessment::ImpactReport;
    private import SysengUC12Workflow::AssessCodeChangeImpactWorkflow;

    state def UC12InvocationLifecycle {
        doc /* A submitted pair creates one invocation. Its terminal state retains
               the workflow's reply. Clarification creates another invocation. */
        in item repository : RepositoryEvidence;
        in item change : SubmittedChange;
        ref item retained : ImpactReport[0..1];

        entry; then assessing;
        state assessing {
            entry action evaluate {
                first start;
                then action run : AssessCodeChangeImpactWorkflow {
                    in item :>> submittedRepository = repository;
                    in item :>> submittedChange = change;
                }
                then action retainReply { assign retained := run.report; }
                then done;
            }
        }
        transition complete first assessing
            if retained->notEmpty() and not retained.incomplete then completeReported;
        transition partial first assessing
            if retained->notEmpty() and retained.incomplete then partialReported;
        state completeReported;
        state partialReported;
    }
    dependency from UC12InvocationLifecycle::complete to SysengUC12Verification::VerifyChangeImpactAndDependencyPaths;
    dependency from UC12InvocationLifecycle::partial to SysengUC12Verification::VerifyImpactGapsAndRetention;
}
