// Keep the native calculation that orders verified prerequisites and
// reports parallel waves. Go checks both returned schedules before use.
package main

import (
	"strings"
)

// nativePlanSource asks OpenSysML to evaluate the generated prerequisite graph.
func nativePlanSource(tasks map[string]*taskRecord) (string, error) {
	members, err := nativePlanMembers(tasks)
	if err != nil {
		return "", err
	}
	return `package SysengTDDPlan {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengPlanningTypes::ImplementationTask;
    private import SysengUC02Ordering::OrderTasks;

    calc def PlanTasks {
        return item tasks : ImplementationTask[*] ordered = (
            ` + strings.Join(members, ",\n            ") + `);
    }

    calc def OrderedKeys {
        return attribute keys : String[*] ordered = OrderTasks(PlanTasks(), ()).sourceElement;
    }

    calc def ReadyBatches {
        in ref remaining : ImplementationTask[*] ordered;
        in attribute completed : String[*];
        ref ready : ImplementationTask[*] ordered = remaining->select {
            in task : ImplementationTask;
            task.prerequisites->forAll { in key : String; completed->includes(key) }
        };
        return attribute keys : String[*] ordered nonunique =
            if remaining->isEmpty() ? () else
            if ready->isEmpty() ? ("#blocked") else (
                ready.sourceElement, "#batch",
                ReadyBatches(remaining->select {
                    in task : ImplementationTask; not ready.sourceElement->includes(task.sourceElement)
                }, (completed, ready.sourceElement))
            );
    }

    calc def ParallelKeys {
        return attribute keys : String[*] ordered nonunique = ReadyBatches(PlanTasks(), ());
    }
}
`, nil
}
