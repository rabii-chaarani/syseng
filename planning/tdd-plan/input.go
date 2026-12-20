// Decode the architecture export before projecting its work into Red and
// Green tasks. The outer model revision identifies the approved snapshot;
// later compilation compares it with the scaffold and the copied model.
//
// Task records are deliberately kept as JSON field maps. Callers can carry
// tool and source metadata alongside the scheduler fields, and extending
// the export should not discard that metadata for Green or verification
// records. Validate the object shape at this boundary so the phase and
// wiring steps can address rows by ID. The task map in the input is
// unmodified when a caller requests the opt-in component split. The
// projector clones its fields before adding task phases or dependencies.
package main

import (
	"fmt"
)

type planInput struct {
	revision string
	tasks    map[string]*taskRecord
}

// decodePlan preserves caller-defined fields while validating the task map.
func decodePlan(data []byte) (planInput, error) {
	fields, err := jsonObject(data)
	if err != nil {
		return planInput{}, fmt.Errorf("invalid architecture plan JSON: %w", err)
	}
	revision, err := optionalJSONString(fields, "modelRevision")
	if err != nil {
		return planInput{}, err
	}
	raw, exists := fields["tasks"]
	if !exists {
		return planInput{}, fmt.Errorf("architecture plan tasks must be an object")
	}
	taskFields, err := jsonObject(raw)
	if err != nil {
		return planInput{}, fmt.Errorf("architecture plan tasks must be an object")
	}
	tasks := make(map[string]*taskRecord, len(taskFields))
	for name, raw := range taskFields {
		fields, err := jsonObject(raw)
		if err != nil {
			return planInput{}, fmt.Errorf("task %s must be an object", name)
		}
		tasks[name] = &taskRecord{fields: fields}
	}
	return planInput{revision: revision, tasks: tasks}, nil
}
