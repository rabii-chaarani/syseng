// Decode the schema fields the projector owns and preserve the rest of
// the input as JSON. Required strings and objects must be the declared
// types. Optional revisions are allowed for projection-only input; the
// full generator always checks its two revisions against the frozen model.
// New task fields are encoded one at a time so the complete records can
// share the same representation as caller-defined tasks and carry their
// exact model and verification reference arrays.
package main

import (
	"encoding/json"
	"fmt"
)

// jsonString rejects missing and non-string values at the input boundary.
func jsonString(raw json.RawMessage, name string) (string, error) {
	var value *string
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil || value == nil {
		return "", fmt.Errorf("%s must be a string", name)
	}
	return *value, nil
}

// optionalJSONString lets project-only callers omit revisions; full generation pins them.
func optionalJSONString(fields map[string]json.RawMessage, name string) (string, error) {
	if _, exists := fields[name]; !exists {
		return "", nil
	}
	return jsonString(fields[name], name)
}

// jsonObject validates an object without narrowing its future fields.
func jsonObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil || object == nil {
		return nil, fmt.Errorf("expected object")
	}
	return object, nil
}

// newTask encodes only fields owned by generated work items.
func newTask(values map[string]any) (*taskRecord, error) {
	fields := make(map[string]json.RawMessage, len(values))
	for name, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		fields[name] = data
	}
	return &taskRecord{fields: fields}, nil
}

// rawArray copies array elements without interpreting model reference fields.
func rawArray(raw json.RawMessage) ([]json.RawMessage, error) {
	var values []json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil || values == nil {
		return nil, fmt.Errorf("expected array")
	}
	return values, nil
}
