package SysengUC12ChangeEvidence {
    private import ScalarValues::String;
    private import SequenceFunctions::notEmpty;
    private import SysengUC12::AssessCodeChangeImpact;
    private import SysengUC12Assessment::ImpactAssessmentReport;
    private import SysengUC12Evidence::RepositoryEvidence;
    private import SysengUC12Evidence::SubmittedChange;
    private import SysengUC12Workflow::AssessCodeChangeImpactWorkflow;

    action def AssessChangeImpactWithEvidence {
        doc /* Assess the part of the submitted change that the evidence
               supports. The effective inputs contain only independently
               established targets and relationships. Omit relationships
               whose validity depends on the unresolved change evidence. */
        in item submittedRepository : RepositoryEvidence;
        in item submittedChange : SubmittedChange;
        in attribute unresolvedChangeEvidence : String[*];
        out item result : ImpactAssessmentReport;

        first start;
        then action trace : AssessCodeChangeImpactWorkflow {
            in item :>> submittedRepository = AssessChangeImpactWithEvidence::submittedRepository;
            in item :>> submittedChange = AssessChangeImpactWithEvidence::submittedChange;
        }
        then resultRoute;
        decide resultRoute;
        if trace.report.incomplete or unresolvedChangeEvidence->notEmpty() then reportPartial;
        else reportComplete;

        action reportPartial {
            assign result := new ImpactAssessmentReport(direct = trace.report.direct,
                downstream = trace.report.downstream, unresolvedTargets = trace.report.unresolvedTargets,
                unresolvedRelations = trace.report.unresolvedRelations, incomplete = true,
                unresolvedChangeEvidence = unresolvedChangeEvidence);
        }
        then done;
        action reportComplete {
            assign result := new ImpactAssessmentReport(direct = trace.report.direct,
                downstream = trace.report.downstream, unresolvedTargets = (), unresolvedRelations = (),
                incomplete = false, unresolvedChangeEvidence = ());
        }
        then done;
    }

    dependency impactEvidenceUseCase from AssessChangeImpactWithEvidence to AssessCodeChangeImpact;
}
