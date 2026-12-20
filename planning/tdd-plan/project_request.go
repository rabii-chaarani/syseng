// The legacy Python caller sends one request containing the two input
// documents and the component-splitting option. Parse that envelope
// without rewriting its documents before projection. Unknown task
// fields remain available to their original consumers. Encode the result
// from the same Go rules used by the generator. This path computes task
// definitions and dependencies without invoking OpenSysML or opening
// an output file.
package main

import (
	"encoding/json"
)

// projectRequest is the stdin contract used by Python's unchanged with_red_green callers.
func projectRequest(input []byte) ([]byte, error) {
	var request struct {
		Plan              json.RawMessage `json:"plan"`
		Scaffold          json.RawMessage `json:"scaffold"`
		ComponentSubtasks bool            `json:"componentSubtasks"`
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, err
	}
	tasks, err := withRedGreen(request.Plan, request.Scaffold, request.ComponentSubtasks)
	if err != nil {
		return nil, err
	}
	output, err := sortedTaskOutput(tasks)
	if err != nil {
		return nil, err
	}
	return json.Marshal(output)
}

// sortedTaskOutput encodes tasks deterministically while retaining unknown fields.
func sortedTaskOutput(tasks map[string]*taskRecord) (map[string]json.RawMessage, error) {
	output := make(map[string]json.RawMessage, len(tasks))
	for _, key := range sortedTaskKeys(tasks) {
		data, err := encodeTask(tasks[key])
		if err != nil {
			return nil, err
		}
		output[key] = data
	}
	return output, nil
}
