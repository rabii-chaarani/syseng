package main

import "slices"

// The ordering pass already established that a cycle exists. Follow only
// unranked dependencies to produce a reproducible closed path.
func cyclePath(ids []string, graph map[string][]string, rank map[string]int) []string {
	var path []string
	remaining := func(id string) bool { return rank[id] == 0 }
	id := ids[slices.IndexFunc(ids, remaining)]
	for {
		if start := slices.Index(path, id); start >= 0 {
			return append(path[start:], id)
		}
		path = append(path, id)
		next := graph[id]
		id = next[slices.IndexFunc(next, remaining)]
	}
}
