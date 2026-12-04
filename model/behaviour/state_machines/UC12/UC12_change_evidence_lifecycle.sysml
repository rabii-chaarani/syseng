package SysengUC12ChangeEvidenceLifecycle {
    private import SysengUC12Assessment::ImpactAssessmentReport;
    private import SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence;
    private import SysengUC12EvidenceSubmission::ImpactEvidenceSubmission;

    state def UC12EvidenceInvocationLifecycle {
        doc /* One invocation retains the exact assessment before deciding
               its terminal state. Clarification starts another invocation
               with its own submitted and unresolved evidence. */
        in item submitted : ImpactEvidenceSubmission;
        ref item retained : ImpactAssessmentReport[0..1];

        entry; then assessing;
        state assessing {
            entry action evaluate {
                first start;
                then action assess : AssessChangeImpactWithEvidence {
                    in item :>> submittedRepository = submitted.repository;
                    in item :>> submittedChange = submitted.change;
                    in attribute :>> unresolvedChangeEvidence = submitted.unresolvedChangeEvidence;
                }
                then action retainReply { assign retained := assess.result; }
                then done;
            }
        }
        transition complete first assessing
            if retained.incomplete == false then completeReported;
        transition partial first assessing
            if retained.incomplete == true then partialReported;
        state completeReported;
        state partialReported;
    }
    dependency from UC12EvidenceInvocationLifecycle::complete to SysengUC12Verification::VerifyChangeImpactAndDependencyPaths;
    dependency from UC12EvidenceInvocationLifecycle::partial to SysengUC12Verification::VerifyImpactGapsAndRetention;
}
