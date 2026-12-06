// Keep the port contract prerequisites separate from ordinary setup and
// peer work. A split is appropriate only when distinct local port names
// cover the component's entire contract set. If the graph contains a
// single endpoint or two qualified names would produce the same child
// ID, the original component task owns the unsplit acceptance scope.
package main

import (
	"sort"
	"strings"
)

// componentContracts isolates typed ports from ordinary prerequisites.
func componentContracts(prerequisites []string) map[string]bool {
	contracts := map[string]bool{}
	for _, prerequisite := range prerequisites {
		if strings.HasPrefix(prerequisite, "PortContracts.") {
			contracts[prerequisite] = true
		}
	}
	return contracts
}

// sortedEndpointKeys stabilizes child task creation and aggregate acceptance.
func sortedEndpointKeys(endpoints map[string]endpointLink) []string {
	keys := make([]string, 0, len(endpoints))
	for key := range endpoints {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// completeEndpointSet rejects duplicate ports and incomplete contract coverage.
func completeEndpointSet(endpoints map[string]endpointLink, contracts map[string]bool) bool {
	ports, covered := map[string]bool{}, map[string]bool{}
	for endpoint, link := range endpoints {
		_, port := endpointParts(endpoint)
		if port == "" || ports[port] {
			return false
		}
		ports[port], covered[link.contract] = true, true
	}
	return len(endpoints) >= 2 && len(endpoints) == len(ports) && sameSet(covered, contracts)
}
