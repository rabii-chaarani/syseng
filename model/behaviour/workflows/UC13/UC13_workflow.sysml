package SysengUC13Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC13Resolution::ResolveEditTargets;
    private import SysengSystem::Syseng;
    private import SysengUC13::LocateCodeElementsToEdit;

    private import SysengUC13Evidence::*;

    action def LocateEditTargets {
        doc /* One invocation evaluates the submitted intent and repository
               evidence before the caller opens source. Clarification starts
               a new invocation with the newly submitted inputs. */
        in item submittedIntent : EditIntent;
        in item submittedEvidence : EditEvidence[*];
        out item targets : EditEvidence[*];
        out attribute gaps : String[*];
        out attribute complete : Boolean;
        first start;
        then action resolve : ResolveEditTargets {
            in item :>> intent = submittedIntent;
            in item :>> repositoryEvidence = submittedEvidence;
        }
        then action prepareReply {
            assign targets := resolve.targets;
            assign gaps := resolve.gaps;
        }
        then route;
        decide route;
        if gaps->isEmpty() then returnComplete;
        else returnIncomplete;
        action returnComplete { assign complete := true; }
        then done;
        action returnIncomplete { assign complete := false; }
        then done;
    }

    part syseng : Syseng { perform action locate : LocateEditTargets; }
    dependency useCaseTrace from LocateEditTargets to LocateCodeElementsToEdit;
}
