package SysengUC02Ordering {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::ImplementationTask;

    calc def OrderTasks {
        doc /* Visit tasks in stable model identity order and take the first
               whose prerequisites have been emitted. Stop when no task is
               ready. The caller must check that the returned order covers
               all requested tasks before using it. */
        in ref remaining : ImplementationTask[*] ordered;
        in attribute emitted : String[*];
        ref ready : ImplementationTask[*] ordered = remaining->select {
            in task : ImplementationTask;
            task.prerequisites->forAll { in key : String; emitted->includes(key) }
        };
        return ref orderedTasks : ImplementationTask[*] ordered =
            if ready->isEmpty() ? () else
                (ready#(1), OrderTasks(remaining->select {
                    in task : ImplementationTask; task.sourceElement != ready#(1).sourceElement
                }, (emitted, ready#(1).sourceElement)));
    }
}
