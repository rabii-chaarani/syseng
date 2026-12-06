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

    analysis def AssessContinuationInputs {
        doc /* Exercise the approved effect-free order on observed inputs.
               Check the selected route and retained model selection. */
        subject system : Syseng;
        in item call : PlanningCall;
        in item observations : PlanningWorkflowObservations;
        in attribute expected : PlanningOrderDisposition;
        in attribute expectedSelections : String[*] ordered;
        in attribute expectedPin : String[0..1];
        action assess : OrderTrustedPlanningCall {
            in item :>> incoming = call;
            in attribute :>> caller = "owner";
            in item :>> observations = AssessContinuationInputs::observations;
        }
        out attribute decision : PlanningOrderDisposition = assess.disposition;
        out attribute retainedSelections : String[*] ordered =
            if ChecksSelections(decision) ? assess.checkPlanInputs.verifySelections.selected else ();
        out attribute pin : String[0..1] =
            if ChecksSelections(decision) ? assess.verifyRevision.pin else ();
        return verdict : VerdictKind =
            if decision != expected ? VerdictKind::fail
            else if decision == PlanningOrderDisposition::operationError ? VerdictKind::pass
            else if retainedSelections == expectedSelections and pin == expectedPin ? VerdictKind::pass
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
