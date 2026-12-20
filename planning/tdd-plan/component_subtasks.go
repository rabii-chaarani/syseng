// Allocate a persistent child ID from the component group and local port.
// Reject collisions with existing architecture tasks before touching any
// consumer. Build the child using its typed contract and model references,
// then replace the parent dependency only on wires mapped to this endpoint.
// The aggregate component is handled later when work is expanded into phases.
package main

import "fmt"

// addEndpointSubtask creates one child before updating its modeled wire consumers.
func addEndpointSubtask(tasks map[string]*taskRecord, parent, endpoint string, link endpointLink) (string, error) {
	base := tasks[parent]
	group, err := taskText(base, "group")
	if err != nil {
		return "", err
	}
	_, port := endpointParts(endpoint)
	child := group + ".port." + port + ".implement"
	if _, exists := tasks[child]; exists {
		return "", fmt.Errorf("component subtask already exists: %s", child)
	}
	task, err := endpointSubtask(group, endpoint, link, base)
	if err != nil {
		return "", err
	}
	tasks[child] = task
	if err := rewireEndpointWires(tasks, parent, child, link.wires); err != nil {
		return "", err
	}
	return child, nil
}
