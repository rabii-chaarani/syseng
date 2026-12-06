package SysengUC02ContinuationInputExecution {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengPlanningTypes::PlanningCall;
    private import SysengUC02Observations::PlanningWorkflowObservations;
    private import SysengUC02TrustedOrder::OrderTrustedPlanningCall;
    private import SysengUC02TrustedWork::ChecksSelections;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import VerificationCases::VerdictKind;

    item def ContinuationInputExample {
        doc /* The exact controlled observations and independent outcome oracle. */
        item call : PlanningCall;
        item observations : PlanningWorkflowObservations;
        attribute expected : PlanningOrderDisposition;
        attribute expectedSelections : String[*] ordered;
        attribute expectedPin : String[0..1];
    }

    analysis def AssessContinuationInputs {
        doc /* Exercise the approved effect-free order on observed inputs.
               Check the selected route and retained model selection. */
        subject system : Syseng;
        in item example : ContinuationInputExample;
        out attribute decision : PlanningOrderDisposition;
        out attribute retainedSelections : String[*] ordered;
        out attribute pin : String[0..1];
        first start;
        then action assess : OrderTrustedPlanningCall {
            in item :>> incoming = example.call;
            in attribute :>> caller = "owner";
            in item :>> observations = example.observations;
        }
        then action observe {
            assign decision := assess.disposition;
            assign retainedSelections := if ChecksSelections(decision) ?
                assess.checkPlanInputs.verifySelections.selected else ();
            assign pin := if ChecksSelections(decision) ? assess.verifyRevision.pin else ();
        }
        then done;
        return verdict : VerdictKind =
            if decision != example.expected ? VerdictKind::fail
            else if decision == PlanningOrderDisposition::operationError ? VerdictKind::pass
            else if retainedSelections == example.expectedSelections and pin == example.expectedPin ? VerdictKind::pass
            else VerdictKind::fail;
    }

    analysis def CheckInputAbort :> AssessContinuationInputs {
        doc /* Aborted acquisition, lookup or resolution selects no domain
               action and issues no save on this modeled route. */
    }
    dependency modeledVerification15 from
        SysengUC02ContinuationVerification::VerifyPlanningInputAbortPreservesAcceptedState to CheckInputAbort;

    analysis def CheckAuthoritativeInputRoutes :> AssessContinuationInputs {
        doc /* Independently established absence, corrections and rule
               observations choose their exact modeled domain routes. */
    }
    dependency modeledVerification16 from
        SysengUC02ContinuationVerification::VerifyAuthoritativePlanningInputOutcomes to CheckAuthoritativeInputRoutes;
}
