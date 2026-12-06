// Split opt-in work only when the architecture has a complete mapping from
// a component to the endpoint contracts it consumes. Keep all ordinary
// tasks in the plan and retain the component as the aggregate implementation
// task. For each eligible component, collect its endpoint children in a
// stable order so their model references and tests can be located later.
//
// Validate the original graph before editing wire dependencies. Work on
// cloned records so the caller can still generate a broad plan from the
// same architecture input using the default mode.
package main

import (
	"fmt"
)

// splitComponentTasks narrows only complete multi-endpoint components.
func splitComponentTasks(input map[string]*taskRecord) (map[string]*taskRecord, map[string][]string, error) {
	refined := cloneTasks(input)
	if err := checkComponentGraph(refined); err != nil {
		return nil, nil, err
	}
	subtasks := map[string][]string{}
	for _, name := range sortedTaskKeys(refined) {
		task := refined[name]
		group, err := taskText(task, "group")
		if err != nil {
			return nil, nil, fmt.Errorf("task %s: %w", name, err)
		}
		if name != group+".implement" {
			continue
		}
		children, err := splitComponent(refined, name, task)
		if err != nil {
			return nil, nil, err
		}
		if len(children) != 0 {
			subtasks[name] = children
		}
	}
	return refined, subtasks, nil
}
