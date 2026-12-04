package SysengUC02Ordering {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::ImplementationTask;

    calc def OrderTasks {
        doc /* Given an acyclic, complete closure in stable model identity order,
               repeatedly take the first task whose prerequisites have been emitted. */
        in ref remaining : ImplementationTask[*] ordered;
        in attribute emitted : String[*];
        ref ready : ImplementationTask[*] ordered = remaining->select {
            in task : ImplementationTask;
            task.prerequisites->forAll { in key : String; emitted->includes(key) }
        };
        return ref orderedTasks : ImplementationTask[*] ordered =
            if remaining->isEmpty() ? () else
                (ready#(1), OrderTasks(remaining->select {
                    in task : ImplementationTask; task.sourceElement != ready#(1).sourceElement
                }, (emitted, ready#(1).sourceElement)));
    }
}
