package artifactgeneration

func sourceGoReachable(current, target string, graph map[string][]string, seen map[string]bool) bool {
	if current == target {
		return true
	}
	if seen[current] {
		return false
	}
	seen[current] = true
	for _, next := range graph[current] {
		if sourceGoReachable(next, target, graph, seen) {
			return true
		}
	}
	return false
}

func sourceGoImportGraph(plan *sourceGoPlan) map[string][]string {
	graph := make(map[string][]string)
	for _, unit := range plan.units {
		for _, target := range sourceGoActiveReferences(unit) {
			if unit.directory != target.unit.directory {
				graph[unit.directory] = append(graph[unit.directory], target.unit.directory)
			}
		}
	}
	return graph
}
