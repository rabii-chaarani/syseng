// Resolve endpoint ownership through the architecture's modeled wire
// records. A wire must name the component's implementation task as a
// prerequisite before it is considered. Its trace names the connection
// and two endpoints. Exactly one endpoint's owning type must match a
// modeled type on the component being split.
//
// Group consumers by that endpoint and require each consumer to agree on
// the typed contract. A component can expose several endpoints with the
// same contract; group by qualified endpoint name rather than merging
// them into one shared test. Multiple wires through one endpoint become
// separate modeled routes of the same child acceptance slice.
//
// Return no endpoints for an ambiguous component. The caller retains
// the original broad task in that case, which prevents a partially
// narrowed dependency graph. Stable wire order keeps the resulting route
// list reproducible and supports exact evidence lookup. The caller
// performs the remaining coverage check across all component contracts
// before it creates or rewires any tasks.
package main

import "strings"

type endpointLink struct {
	contract string
	wires    []string
}

// connectedEndpoints groups wires only when each endpoint and contract trace is unique.
func connectedEndpoints(tasks map[string]*taskRecord, component string, task *taskRecord, contracts map[string]bool) map[string]endpointLink {
	model, ok := modelStrings(task, "model")
	if !ok {
		return map[string]endpointLink{}
	}
	modelNames := map[string]bool{}
	for _, name := range model {
		modelNames[name] = true
	}
	endpoints := map[string]endpointLink{}
	for _, name := range sortedTaskKeys(tasks) {
		wire := tasks[name]
		if !strings.Contains(name, ".wire.") {
			continue
		}
		prerequisites, _ := taskStrings(wire, "prerequisites")
		if !containsString(prerequisites, component) {
			continue
		}
		endpoint, contract, ok := matchedWire(wire, prerequisites, modelNames, contracts)
		if !ok {
			return map[string]endpointLink{}
		}
		link := endpoints[endpoint]
		if link.contract != "" && link.contract != contract {
			return map[string]endpointLink{}
		}
		link.contract = contract
		link.wires = append(link.wires, name)
		endpoints[endpoint] = link
	}
	return endpoints
}
