package SysengUC02OrderingAnalysis {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengPlanningTypes::ImplementationTask;
    private import SysengUC02Ordering::OrderTasks;

    analysis def AssessPrerequisiteOrdering {
        doc /* Assess a selected prerequisite closure with unique task
               identities in stable model order. Compare the ordering
               result with the expected task sequence and completeness.
               A partial sequence identifies an ordering failure in the
               planning workflow. */
        subject system : Syseng;
        in item tasks : ImplementationTask[1..*] ordered;
        in attribute expectedOrder : String[*] ordered;
        in attribute expectedComplete : Boolean;

        objective {
            doc /* Shared prerequisites and independent tasks yield the
                   expected full order. A blocked set terminates with an
                   incomplete order. */
        }

        ref orderedTasks : ImplementationTask[*] ordered = OrderTasks(tasks, ());
        attribute complete : Boolean = orderedTasks->size() == tasks->size();
        return meetsCriteria : Boolean =
            (complete == expectedComplete) and orderedTasks.sourceElement == expectedOrder;
    }

    dependency orderingRequirements from AssessPrerequisiteOrdering to
        SysengUC02Requirements::orderPlanByPrerequisites,
        SysengUC02Requirements::generateImplementationPlanFromSelectedScenarios;
}
