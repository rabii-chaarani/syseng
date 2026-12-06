// The emitted batch order comes from OpenSysML. Compare membership and
// cardinality for each wave so a duplicate or an omitted ready task cannot
// take the place of another one. Extend the completed set after the whole
// wave has been validated, which prevents prerequisites in the same
// wave from satisfying each other.
package main

import "fmt"

// The model's batch token list is a schedule contract, not a suggestion for optimization.
// Each batch must contain every currently ready task, with no early or omitted work.
// Keeping completed tasks as a set makes readiness independent of incidental map order.
// The result is rejected if the graph contains a cycle or leaves any task unplanned.
// Duplicate task names are caught by comparing set membership and list length.
// Missing final batches fail the completion count even when earlier batches were valid.
// Returned batch order stays intact for downstream ledger display.
// validateBatches compares OpenSysML's batches with the exact ready set at each step.
func validateBatches(tasks map[string]*taskRecord, tokens []string) ([][]string, error) {
	batches, err := batchesFromTokens(tokens)
	if err != nil {
		return nil, err
	}
	complete := map[string]bool{}
	for _, batch := range batches {
		ready := readyTasks(tasks, complete)
		if len(ready) == 0 || !sameSet(ready, stringSet(batch)) || len(batch) != len(ready) {
			return nil, fmt.Errorf("an OpenSysML batch differs from its ready task set")
		}
		for _, key := range batch {
			complete[key] = true
		}
	}
	if len(complete) != len(tasks) {
		return nil, fmt.Errorf("OpenSysML returned an incomplete batch schedule")
	}
	return batches, nil
}

// readyTasks marks unfinished rows whose complete prerequisite set has passed.
// Empty prerequisite arrays are ready in the first batch.
// Tasks emitted by earlier batches are excluded before readiness is evaluated.
func readyTasks(tasks map[string]*taskRecord, complete map[string]bool) map[string]bool {
	ready := map[string]bool{}
	for key, task := range tasks {
		if complete[key] {
			continue
		}
		prerequisites, _ := taskStrings(task, "prerequisites")
		allComplete := true
		for _, prerequisite := range prerequisites {
			allComplete = allComplete && complete[prerequisite]
		}
		if allComplete {
			ready[key] = true
		}
	}
	return ready
}
