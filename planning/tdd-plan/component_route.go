// Accept only the endpoint and contract established by the modeled
// connection. A wire trace must contain the connection followed by two
// endpoint references. Check the owning qualified definitions to find
// the port exposed by the component. Keep exact names because two
// components can define ports with the same local name.
//
// A single typed contract must appear among the wire prerequisites and
// the component's own contracts. Ambiguous endpoints and contradictory
// contracts leave the component's work in its original aggregate task.
package main

import (
	"strings"
)

// matchedWire identifies the sole appropriate port and contract for a known consumer wire.
func matchedWire(wire *taskRecord, prerequisites []string, modelNames, contracts map[string]bool) (string, string, bool) {
	references, ok := modelStrings(wire, "model")
	if !ok || len(references) != 3 {
		return "", "", false
	}
	matches := ownedEndpoints(references[1:], modelNames)
	contract, ok := wireContract(prerequisites, contracts)
	if len(matches) != 1 || !ok {
		return "", "", false
	}
	return matches[0], contract, true
}

// ownedEndpoints requires the wire's endpoint type to be part of the component model.
func ownedEndpoints(references []string, model map[string]bool) []string {
	var matches []string
	for _, reference := range references {
		owner, _ := endpointParts(reference)
		if model[owner] {
			matches = append(matches, reference)
		}
	}
	return matches
}

// wireContract requires one port contract shared with the component.
func wireContract(prerequisites []string, contracts map[string]bool) (string, bool) {
	var required string
	for _, prerequisite := range prerequisites {
		if strings.HasPrefix(prerequisite, "PortContracts.") {
			if required != "" {
				return "", false
			}
			required = prerequisite
		}
	}
	return required, required != "" && contracts[required]
}
