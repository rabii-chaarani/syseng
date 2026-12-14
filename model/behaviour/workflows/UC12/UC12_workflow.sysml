package SysengUC12Workflow {
    private import SysengUC12Evidence::*;
    private import SysengUC12Resolution::ResolveImpactInputs;
    private import SysengUC12Assessment::*;
    private import SysengUC12::AssessCodeChangeImpact;
    private import SysengSystem::Syseng;

    action def AssessCodeChangeImpactWorkflow {
        doc /* One invocation uses only its submitted state and change.
               Clarification supplies a fresh pair. Keys identify both code
               elements and behaviours. Each downstream entry carries its path. */
        in item submittedRepository : RepositoryEvidence;
        in item submittedChange : SubmittedChange;
        out item report : ImpactReport;
        first start;
        then action resolve : ResolveImpactInputs {
            in item :>> repository = submittedRepository;
            in item :>> change = submittedChange;
        }
        then action assess : AssessDependencies {
            in attribute :>> direct = resolve.direct;
            in attribute :>> unresolvedTargets = resolve.unresolvedTargets;
            in item :>> live = resolve.live;
        }
        then action reply { assign report := assess.report; }
        then done;
    }
    part syseng : Syseng { perform action assess : AssessCodeChangeImpactWorkflow; }
    dependency impactWorkflowUseCase from AssessCodeChangeImpactWorkflow to AssessCodeChangeImpact;
}
