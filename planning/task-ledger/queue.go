// The list projection adds the execution rank without changing the task's
// historical batch or serial fields. Filtering preserves that rank for
// hand-offs and follow-up queries.
//
// Order only tasks selected by the database's ready predicate when
// building the dispatch queue. A stable Green-first sort preserves the
// dependency ranking within each priority group. The paired Red already
// completed before a Green becomes eligible. An unfinished task with a
// higher priority can never bypass its prerequisites.
package main

import (
	"slices"
	"sort"
)

func orderedList(tasks []taskSummary, rank map[string]int, include func(taskSummary) bool) []taskSummary {
	result := make([]taskSummary, 0, len(tasks))
	for _, task := range tasks {
		if include(task) {
			task.ExecutionOrder = rank[task.ID]
			result = append(result, task)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ExecutionOrder < result[j].ExecutionOrder })
	return result
}

func readyList(tasks []taskSummary, ids []string, rank map[string]int) []taskSummary {
	result := orderedList(tasks, rank, func(t taskSummary) bool { return slices.Contains(ids, t.ID) })
	sort.SliceStable(result, func(i, j int) bool { return green(result[i]) && !green(result[j]) })
	return result
}

func green(task taskSummary) bool {
	return task.Phase != nil && *task.Phase == "green"
}
