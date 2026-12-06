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

// clone copies the field map; RawMessage bytes remain immutable.
func (task *taskRecord) clone() *taskRecord {
	fields := make(map[string]json.RawMessage, len(task.fields))
	for name, value := range task.fields {
		fields[name] = value
	}
	return &taskRecord{fields: fields}
}

// string reads required schema text without coercing numbers or nulls.
func (task *taskRecord) string(name string) (string, error) {
	value, err := jsonString(task.fields[name], name)
	if err != nil {
		return "", fmt.Errorf("task field %s: %w", name, err)
	}
	return value, nil
}

// strings reads ordered task keys used by dependency and ownership checks.
func (task *taskRecord) strings(name string) ([]string, error) {
	var values []string
	if err := json.Unmarshal(task.fields[name], &values); err != nil || values == nil {
		return nil, fmt.Errorf("task field %s must be a string array", name)
	}
	return values, nil
}

// rawStrings ignores non-string model entries where endpoint matching permits it.
func (task *taskRecord) rawStrings(name string) ([]string, bool) {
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

// set replaces one field without converting the task's unowned JSON values.
func (task *taskRecord) set(name string, value any) error {
	data, err := json.Marshal(value)
	if err == nil {
		task.fields[name] = data
	}
	return err
}

// fieldJSON reassembles a preserved task object for plan output.
func (task *taskRecord) fieldJSON() ([]byte, error) {
	return json.Marshal(task.fields)
}
