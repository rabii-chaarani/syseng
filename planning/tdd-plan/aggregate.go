package main

import "sort"

// Endpoint splitting is opt-in, so this path runs only after complete model routes exist.
// The parent keeps its Red task; each child waits for that Red, and Green waits for every child.
// Sorting parents and endpoints keeps prerequisite arrays deterministic for review.
// A partial or ambiguous endpoint map never reaches this layer and leaves broad tasks intact.
// Keep this edit after ownership validation so the aggregate cannot replace Red evidence.
// attachSubtasks marks split Green work as aggregate and retains its Red gate.
func attachSubtasks(tasks map[string]*taskRecord, subtasks map[string][]string) error {
	parents := make([]string, 0, len(subtasks))
	for parent := range subtasks {
		parents = append(parents, parent)
	}
	sort.Strings(parents)
	for _, parent := range parents {
		green := tasks[parent]
		if green == nil {
			return aggregateParentMissing(parent)
		}
		if err := markAggregate(green, parent, subtasks[parent]); err != nil {
			return err
		}
		for _, child := range subtasks[parent] {
			if err := requireRedBeforeChild(tasks[child], parent); err != nil {
				return err
			}
		}
	}
	return nil
}
