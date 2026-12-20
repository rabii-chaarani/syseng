package discovery

import (
	"maps"
	"slices"
)

const (
	unseen = iota
	active
	ready
)

// cycleSearch uses the active depth-first path to mark cycles without marking
// ancestors whose prerequisites lead to a cycle but do not participate in it.
type cycleSearch struct {
	tasks  map[string]Task
	state  map[string]int
	stack  []string
	cyclic map[string]bool
}

func cyclicTasks(tasks map[string]Task) map[string]bool {
	search := cycleSearch{
		tasks: tasks, state: make(map[string]int, len(tasks)),
		stack: make([]string, 0, len(tasks)), cyclic: make(map[string]bool),
	}
	// Map traversal would make the depth-first tree depend on iteration order.
	// Start from the same task order so diagnostics stay reproducible.
	for _, id := range slices.Sorted(maps.Keys(tasks)) {
		if search.state[id] == unseen {
			search.visit(id)
		}
	}
	return search.cyclic
}

func (search *cycleSearch) visit(id string) {
	search.state[id] = active
	search.stack = append(search.stack, id)
	for _, prerequisite := range search.tasks[id].Prerequisites {
		// Missing edges are reported by prerequisite validation. There is no
		// task to visit here.
		if _, exists := search.tasks[prerequisite]; !exists {
			continue
		}
		switch search.state[prerequisite] {
		case unseen:
			search.visit(prerequisite)
		case active:
			search.markActiveCycle(prerequisite)
		}
	}
	search.stack = search.stack[:len(search.stack)-1]
	search.state[id] = ready
}

func (search *cycleSearch) markActiveCycle(first string) {
	// An active prerequisite is on the current path. The suffix beginning
	// there closes the cycle and all earlier ancestors remain unmarked.
	for _, id := range search.stack[slices.Index(search.stack, first):] {
		search.cyclic[id] = true
	}
}
