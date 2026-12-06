package SysengUC02PlanInputOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Observations::*;
    private import SysengUC02EvidenceOrder::*;
    private import SysengUC02RuleEvidenceOrder::AcquirePlanningRulesEvidence;
    private import SysengUC02TrustedSelections::CompareTrustedScenarioSelections;

    action def CheckTrustedPlanInputs {
        doc /* Resolve selections at the verified revision before reading the
               current engineer configuration. This step changes no accepted state. */
        in item incoming : PlanningCall;
        in item accepted : RequestEvidence[0..1];
        in attribute route : CallRoute;
        in item revision : PlanningRevision;
        in attribute pin : String;
        in item evidence : PlanningWorkflowObservations;
        out attribute readinessVerdict : PlanningOrderDisposition = PlanningOrderDisposition::operationError;
        action verifyRules : AcquirePlanningRulesEvidence {
            in attribute :>> pinnedRevision = pin;
            in item :>> configuration = evidence.configuration;
            in item :>> resolution = evidence.resolution;
        }
        first start then verifySelections;
        action verifySelections : CompareTrustedScenarioSelections {
            in item :>> incoming = CheckTrustedPlanInputs::incoming;
            in item :>> accepted = CheckTrustedPlanInputs::accepted;
            in attribute :>> route = CheckTrustedPlanInputs::route;
            in item :>> revision = CheckTrustedPlanInputs::revision;
        }
        then selectionRoute;
        decide selectionRoute;
        if verifySelections.priorConflicts->notEmpty() then done;
        if verifySelections.unresolved->notEmpty() then reportUnresolved;
        else verifyRules;
        action reportUnresolved {
            assign readinessVerdict := PlanningOrderDisposition::reportUnresolvedSelections;
        }
        then done;
        succession first verifyRules then reportRuleDisposition;
        action reportRuleDisposition {
            assign readinessVerdict := PlanningDispositionForRules(verifyRules.rulesDisposition);
        }
        then done;
    }
}
