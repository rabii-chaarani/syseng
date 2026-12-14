// A split child covers one modeled endpoint and its known consumer wiring.
// Record the endpoint, exact typed port contract, and wire task IDs.
// Those references identify which controlled-peer behavior the child Red
// must demonstrate. Use the parent model trace alongside the endpoint so
// test evidence can be matched to the original design scope.
//
// Retain setup and other non-port prerequisites from the parent.
// A child copies only its own port contract, which lets independently
// approved endpoints proceed without waiting for unrelated contracts.
package main

import (
	"encoding/json"
	"strings"
)

// endpointSubtask carries the endpoint, contract and exact modeled routes into Red acceptance.
func endpointSubtask(group, endpoint string, link endpointLink, parent *taskRecord) (*taskRecord, error) {
	_, port := endpointParts(endpoint)
	model, err := rawArray(parent.fields["model"])
	if err != nil {
		return nil, err
	}
	endpointJSON, _ := json.Marshal(endpoint)
	model = append(model, endpointJSON)
	prerequisites, err := taskStrings(parent, "prerequisites")
	if err != nil {
		return nil, err
	}
	childPrerequisites := make([]string, 0, len(prerequisites))
	for _, prerequisite := range prerequisites {
		if prerequisite == link.contract || !strings.HasPrefix(prerequisite, "PortContracts.") {
			childPrerequisites = append(childPrerequisites, prerequisite)
		}
	}
	routes := strings.Join(link.wires, ", ")
	return newTask(map[string]any{
		"group": group, "label": "Implement " + group + " " + port + " endpoint",
		"outcome": "Build " + endpoint + " against " + link.contract + " for modeled routes " + routes +
			" and observe replies, blockers, and state with a controlled peer.",
		"model": model, "prerequisites": childPrerequisites,
	})
}
