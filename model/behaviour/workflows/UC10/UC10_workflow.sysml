package SysengUC10Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC10Resolution::ResolveSelection;
    private import SysengUC10Evidence::*;
    private import SysengUC10Attempt::*;
    private import SysengUC10Execution::ExecuteSelectedCheck;
    private import SysengUC10::VerifyLinkedImplementationBehaviour;
    private import SysengSystem::Syseng;

    action def VerifyLinkedBehaviourWorkflow {
        doc /* Resolve one engineer selection in the build context of this attempt.
               Resolver and runner evidence represent responses from those boundaries. */
        in attribute selectedBehaviour : String;
        in attribute selectedCase : String;
        in item resolutions : ResolutionEvidence[1..*];
        in item runner : RunnerEvidence;
        out item reply : VerificationReply;

        first start;
        then action identify : ResolveSelection {
            in attribute :>> behaviour = selectedBehaviour;
            in attribute :>> caseId = selectedCase;
            in item :>> resolutions = VerifyLinkedBehaviourWorkflow::resolutions;
        }
        then decide resolution;
        if identify.failure->notEmpty() then returnFailure;
        else execute;
        action returnFailure { assign reply := identify.failure; }
        then done;
        action execute : ExecuteSelectedCheck {
            in item :>> target = identify.selected.target;
            in item :>> runner = VerifyLinkedBehaviourWorkflow::runner;
            in attribute :>> prior = identify.selected.observations;
        }
        then action returnReply { assign reply := execute.reply; }
        then done;
    }

    part syseng : Syseng { perform action verifyBehaviour : VerifyLinkedBehaviourWorkflow; }
    dependency useCaseTrace from VerifyLinkedBehaviourWorkflow to VerifyLinkedImplementationBehaviour;
}
