package main

// A ready wave contains all tasks whose inputs were ranked in prior waves.
func available(ids []string, graph map[string][]string, rank map[string]int) []string {
	var wave []string
	for _, id := range ids {
		if rank[id] == 0 && orderedPrerequisites(graph[id], rank) {
			wave = append(wave, id)
		}
	}
	return wave
}

func orderedPrerequisites(ids []string, rank map[string]int) bool {
	for _, id := range ids {
		if rank[id] == 0 {
			return false
		}
	}
	return true
}
