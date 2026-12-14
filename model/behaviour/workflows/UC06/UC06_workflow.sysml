package SysengUC06Workflow {
    private import ScalarValues::*;
    private import SysengUC06Context::BuildContext;
    private import SequenceFunctions::*;
    private import SysengUC06Evidence::*;
    private import SysengUC06Selection::ResolveFeature;
    private import SysengSystem::Syseng;
    private import SysengUC06::InvestigateAFailingFeature;

    action def InvestigateFeatureWorkflow {
        doc /* Investigate one selection using the evidence available for this invocation. */
        in item request : InvestigationRequest;
        in item features : FeatureEvidence[*];
        out attribute clarification : String[0..1];
        out item context : InvestigationContext[0..1];
        first start;
        then action resolve : ResolveFeature {
            in attribute :>> selection = request.selection;
            in item :>> features = InvestigateFeatureWorkflow::features;
        }
        then decide resolved;
        if resolve.selected->notEmpty() then collectContext;
        else returnClarification;
        action returnClarification { assign clarification := resolve.clarification; }
        then done;
        action collectContext : BuildContext {
            in item :>> evidence = resolve.selected;
            in attribute :>> symptoms = request.symptoms;
        }
        then action returnContext { assign context := collectContext.context; }
        then done;
    }

    part syseng : Syseng { perform action investigate : InvestigateFeatureWorkflow; }
    dependency useCaseTrace from InvestigateFeatureWorkflow to InvestigateAFailingFeature;
}
