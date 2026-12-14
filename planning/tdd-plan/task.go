// Each projected row has task fields owned by the scheduler and others
// owned by the architecture export. Retain the latter as JSON so future
// fields can pass through without being interpreted or regenerated.
// Projection changes the map, while the original byte slices remain safe
// to share with a cloned task. This matters when a parent and an endpoint
// both carry the same model trace or expected outcome from their source.
//
// Prerequisites are ordered string arrays used by native calculation.
// Endpoint discovery also examines model references that can contain
// records other than qualified names. Ignore those records only for
// discovery and retain the original field in the final plan. The emitter
// adds phase, scheduling and evidence fields by setting individual keys.
package main

import (
	"encoding/json"
	"fmt"
)

// taskRecord edits owned fields while keeping all planner-owned JSON opaque.
type taskRecord struct {
	fields map[string]json.RawMessage
}

// cloneTask copies the field map; RawMessage bytes remain immutable.
func cloneTask(task *taskRecord) *taskRecord {
	fields := make(map[string]json.RawMessage, len(task.fields))
	for name, value := range task.fields {
		fields[name] = value
	}
	return &taskRecord{fields: fields}
}

// taskText reads required schema text without coercing numbers or nulls.
func taskText(task *taskRecord, name string) (string, error) {
	value, err := jsonString(task.fields[name], name)
	if err != nil {
		return "", fmt.Errorf("task field %s: %w", name, err)
	}
	return value, nil
}

// taskStrings reads ordered task keys used by dependency and ownership checks.
func taskStrings(task *taskRecord, name string) ([]string, error) {
	var values []string
	if err := json.Unmarshal(task.fields[name], &values); err != nil || values == nil {
		return nil, fmt.Errorf("task field %s must be a string array", name)
	}
	return values, nil
}

// modelStrings ignores non-string model entries where endpoint matching permits it.
func modelStrings(task *taskRecord, name string) ([]string, bool) {
	var raw []json.RawMessage
	if json.Unmarshal(task.fields[name], &raw) != nil || raw == nil {
		return nil, false
	}
	values := make([]string, 0, len(raw))
	for _, item := range raw {
		if value, err := jsonString(item, name); err == nil {
			values = append(values, value)
		}
	}
	return values, true
}

// setTaskField replaces one field without converting the task's unowned JSON values.
func setTaskField(task *taskRecord, name string, value any) error {
	data, err := json.Marshal(value)
	if err == nil {
		task.fields[name] = data
	}
	return err
}

// encodeTask reassembles a preserved task object for plan output.
func encodeTask(task *taskRecord) ([]byte, error) {
	return json.Marshal(task.fields)
}
