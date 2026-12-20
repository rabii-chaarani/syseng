// The status summary groups rows by their recorded batch for handoff and
// evidence lookup. Those batch numbers can have gaps after amendments and
// require numeric ordering before they are displayed. The dispatch order is
// computed from dependencies in order.go.
//
// The ready view supplies eligibility. Count it independently of the state
// tallies, since a pending row with unmet prerequisites is still pending.
// Keep zero-valued states in each group so consumers can compare snapshots
// without special handling for absent keys. A batch exists as soon as it
// has a task, including batches whose tasks are all completed.
package main

import "slices"

func stateCounts() map[string]int {
	return map[string]int{"pending": 0, "claimed": 0, "blocked": 0, "completed": 0}
}

func summarize(tasks []taskSummary, ready []string) (map[string]int, []map[string]int) {
	counts, byBatch := stateCounts(), make(map[int]map[string]int)
	batchOf := make(map[string]int, len(tasks))
	for _, task := range tasks {
		batch := byBatch[task.Batch]
		if batch == nil {
			batch = stateCounts()
			batch["batch"], batch["ready"] = task.Batch, 0
			byBatch[task.Batch] = batch
		}
		counts[task.State]++
		batch[task.State]++
		batchOf[task.ID] = task.Batch
	}
	for _, id := range ready {
		byBatch[batchOf[id]]["ready"]++
	}
	batches := make([]map[string]int, 0, len(byBatch))
	for _, batch := range byBatch {
		batches = append(batches, batch)
	}
	slices.SortFunc(batches, func(a, b map[string]int) int { return a["batch"] - b["batch"] })
	return counts, batches
}
