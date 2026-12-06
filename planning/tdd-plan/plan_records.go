// Number tasks only after validating both OpenSysML orderings. The ordered
// sequence assigns a serial position, and each parallel wave assigns a batch.
// The original plan format numbers both from one. Number a copy to keep the
// phase projection reusable on its own and preserve the task's other metadata.
// The top-level lists and per-task positions then refer to the same ordering.
// Architecture exports can carry their own old schedule during revision.
// Set order and batch on each output record from the validated calculation.
// Preserve the remaining raw task fields, including metadata that this
// version of the generator does not interpret. If one record cannot be
// encoded, abort assembly before anyone can observe a partial plan file.
package main

import "encoding/json"

func annotateTasks(tasks map[string]*taskRecord, linear []string, batches [][]string) (map[string]json.RawMessage, error) {
	position, batchOf := map[string]int{}, map[string]int{}
	for index, key := range linear {
		position[key] = index + 1
	}
	for index, batch := range batches {
		for _, key := range batch {
			batchOf[key] = index + 1
		}
	}
	output := make(map[string]json.RawMessage, len(tasks))
	for _, key := range sortedTaskKeys(tasks) {
		task := cloneTask(tasks[key])
		if err := setTaskField(task, "order", position[key]); err != nil {
			return nil, err
		}
		if err := setTaskField(task, "batch", batchOf[key]); err != nil {
			return nil, err
		}
		data, err := encodeTask(task)
		if err != nil {
			return nil, err
		}
		output[key] = data
	}
	return output, nil
}
