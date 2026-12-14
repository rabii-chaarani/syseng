// Both commands reuse the task projection. Only full generation invokes
// the native model after verifying the two input pins.
package main

import "fmt"

// Project task validation first so malformed references never invoke the compiler.
// The snapshot is disposable and must be cleaned by generate on every later return path.
// The revision is a content hash over sorted model paths and bytes, not a Git revision.
// Both input documents must pin that exact model before generated source is evaluated.
// This prevents a plan from silently using model changes made after architecture review.
// A mismatch cleans the temporary snapshot and returns before OpenSysML is started.
type preparedPlan struct {
	snapshot modelSnapshot
	tasks    map[string]*taskRecord
}

// preparePlan rejects mismatched pins before OpenSysML receives generated source.
func preparePlan(root string, base, scaffold []byte, components bool) (preparedPlan, error) {
	plan, err := decodePlan(base)
	if err != nil {
		return preparedPlan{}, err
	}
	verification, err := decodeScaffold(scaffold)
	if err != nil {
		return preparedPlan{}, err
	}
	tasks, err := projectTasks(plan, verification, components)
	if err != nil {
		return preparedPlan{}, err
	}
	snapshot, err := snapshotModel(root)
	if err != nil {
		return preparedPlan{}, err
	}
	if snapshot.revision != plan.revision || snapshot.revision != verification.revision {
		snapshot.cleanup()
		return preparedPlan{}, fmt.Errorf("the model, architecture plan and verification scaffold must share a revision")
	}
	return preparedPlan{snapshot: snapshot, tasks: tasks}, nil
}
