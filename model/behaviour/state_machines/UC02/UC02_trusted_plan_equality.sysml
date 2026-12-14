package SysengUC02TrustedPlanEquality {
    private import NaturalFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;

    calc def SamePlanningPlan {
        doc /* Compare exact ordered task content across a typed boundary.
               Separately decoded copies do not share object identity. */
        in item left : ImplementationPlan;
        in item right : ImplementationPlan;
        return attribute same : Boolean =
            left.tasks->size() == right.tasks->size() and SamePlanningTasksAt(left.tasks, right.tasks, 1);
    }

    calc def SamePlanningTasksAt {
        doc /* Preserve dependency order and compare each corresponding task. */
        in item left : ImplementationTask[*] ordered;
        in item right : ImplementationTask[*] ordered;
        in attribute position : Natural;
        return attribute same : Boolean =
            if position > left->size() ? true else
            SamePlanningTask(left#(position), right#(position)) and SamePlanningTasksAt(left, right, position + 1);
    }

    calc def SamePlanningTask {
        doc /* Compare the complete task, including optional observed outcome. */
        in item left : ImplementationTask;
        in item right : ImplementationTask;
        return attribute same : Boolean =
            left.sourceElement == right.sourceElement and left.prerequisites == right.prerequisites and
            left.observableOutcome == right.observableOutcome and left.actions == right.actions and
            left.components == right.components and left.interfaces == right.interfaces and
            left.verificationCases == right.verificationCases and left.gapNotes == right.gapNotes;
    }
}
