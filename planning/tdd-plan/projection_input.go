// The pure projection entry point accepts architecture and scaffold
// inputs without running the model compiler. It is used by the legacy
// function adapter and by tests of the task transformations.
//
// Reject an already projected plan because expanding its Red tasks again
// would create conflicting IDs and invalidate ownership. Clone the base
// map before applying optional endpoint work so callers can generate
// both variants from the same inputs. For opted-in plans, return the
// parent-to-child relationships needed by aggregate Green acceptance.
package main

import (
	"fmt"
	"strings"
)

// withRedGreen is the pure projection endpoint retained for Python callers.
func withRedGreen(planData, scaffoldData []byte, componentSubtasks bool) (map[string]*taskRecord, error) {
	plan, err := decodePlan(planData)
	if err != nil {
		return nil, err
	}
	scaffold, err := decodeScaffold(scaffoldData)
	if err != nil {
		return nil, err
	}
	return projectTasks(plan, scaffold, componentSubtasks)
}

// prepareTasks clones a base plan and optionally narrows ambiguous work into reviewed endpoint slices.
func prepareTasks(plan planInput, componentSubtasks bool) (map[string]*taskRecord, map[string][]string, error) {
	if len(plan.tasks) == 0 {
		return nil, nil, fmt.Errorf("use the architecture plan as the base input")
	}
	for name := range plan.tasks {
		if strings.HasSuffix(name, ".red") {
			return nil, nil, fmt.Errorf("use the architecture plan as the base input")
		}
	}
	original := cloneTasks(plan.tasks)
	var subtasks map[string][]string
	var err error
	if componentSubtasks {
		original, subtasks, err = splitComponentTasks(original)
		if err != nil {
			return nil, nil, err
		}
	}
	return original, subtasks, nil
}
