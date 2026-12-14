package SysengUC02TrustedSelections {
    private import ScalarValues::String;
    private import SysengPlanningTypes::PlanningCall;
    private import SysengUC02Attempt::*;
    private import SysengUC02Selections::SelectedScenarios;
    private import SysengUC02SelectionEvidence::*;

    action def CompareTrustedScenarioSelections {
        doc /* Keep the proposed selection separate from the accepted record.
               A contradiction with previously valid selections stops the call. */
        in item incoming : PlanningCall;
        in item accepted : RequestEvidence[0..1];
        in attribute route : CallRoute;
        in item revision : PlanningRevision;
        out attribute selected : String[*];
        out attribute priorConflicts : String[*];
        out attribute unresolved : String[*];
        first start;
        then action comparePinnedSelections {
            assign selected := SelectedScenarios(incoming, accepted, route);
            assign priorConflicts := UnresolvedAtVerifiedRevision(PreviouslyValidSelections(accepted), revision.scenarioNames);
            assign unresolved := UnresolvedAtVerifiedRevision(selected, revision.scenarioNames);
        }
        then done;
    }
}
