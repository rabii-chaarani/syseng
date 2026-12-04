package SysengUC10LaunchVerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import SysengUC10Workflow::VerifyLinkedBehaviourWorkflow;
    private import SysengUC10VerificationExecution::VerificationExample;
    private import SysengVerificationExecution::SameIdentifiers;
    private import VerificationCases::VerdictKind;

    item def LaunchExample {
        doc /* A selected execution and independently expected runner arguments. */
        item input : VerificationExample;
        attribute check : String;
        attribute functions : String[1..*];
        attribute build : String;
        attribute criteria : String;
    }

    analysis def CheckExecutableCheckTargetsLinkedBehaviour {
        doc /* Run the approved workflow and observe the selected launch arguments. */
        subject system : Syseng;
        in item example : LaunchExample;
        out attribute observedCheck : String;
        out attribute observedFunctions : String[*];
        out attribute observedBuild : String;
        out attribute observedCriteria : String;
        out attribute captureStarted : Boolean;
        out attribute captureComplete : Boolean;
        objective { doc /* Verify exact model resolution and runner dispatch. */ }

        first start;
        then action beginScope { assign captureStarted := true; }
        then action exercise : VerifyLinkedBehaviourWorkflow {
            in attribute :>> selectedBehaviour = example.input.selectedBehaviour;
            in attribute :>> selectedCase = example.input.selectedCase;
            in item :>> resolutions = example.input.resolutions;
            in item :>> runner = example.input.runner;
        }
        then action observe {
            assign observedCheck := exercise.execute.startCheck.checkId;
            assign observedFunctions := exercise.execute.startCheck.functions;
            assign observedBuild := exercise.execute.startCheck.buildId;
            assign observedCriteria := exercise.execute.evaluate.assess.selectedCriteria;
            assign captureComplete := captureStarted;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if observedCheck == example.check and SameIdentifiers(observedFunctions, example.functions)
                and observedBuild == example.build and observedCriteria == example.criteria
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification01 from SysengUC10Verification::VerifyExecutableCheckTargetsLinkedBehaviour
        to CheckExecutableCheckTargetsLinkedBehaviour;
}
