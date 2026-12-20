// Validate dependency IDs before planning any split, so a consumer cannot
// be represented as an isolated endpoint when its prerequisite is unresolved.
// Only a component with a complete endpoint set receives children.
//
// Within a component, create one child per qualified endpoint in stable
// order. Return those IDs to the phase projector, which makes the
// aggregate Green wait for them and keeps the original Red as its own
// acceptance boundary. An incomplete set yields no children and retains
// the existing implementation task.
package main

import (
	"fmt"
)

// checkComponentGraph validates all input dependencies before any rewiring.
func checkComponentGraph(refined map[string]*taskRecord) error {
	for _, name := range sortedTaskKeys(refined) {
		prerequisites, err := taskStrings(refined[name], "prerequisites")
		if err != nil {
			return fmt.Errorf("task %s: %w", name, err)
		}
		if err := validatePrerequisites(name, prerequisites, refined); err != nil {
			return err
		}
	}
	return nil
}

// splitComponent creates children only when the component's ports form a complete plan.
func splitComponent(refined map[string]*taskRecord, name string, task *taskRecord) ([]string, error) {
	prerequisites, _ := taskStrings(task, "prerequisites")
	contracts := componentContracts(prerequisites)
	endpoints := connectedEndpoints(refined, name, task, contracts)
	if !completeEndpointSet(endpoints, contracts) {
		return nil, nil
	}
	children := make([]string, 0, len(endpoints))
	for _, endpoint := range sortedEndpointKeys(endpoints) {
		child, err := addEndpointSubtask(refined, name, endpoint, endpoints[endpoint])
		if err != nil {
			return nil, err
		}
		children = append(children, child)
	}
	return children, nil
}
