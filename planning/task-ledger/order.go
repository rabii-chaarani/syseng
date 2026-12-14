// Schedule the entire dependency graph in waves. Select a wave against the
// ranks assigned by earlier waves, then number its members in historical
// serial order. Evaluating eligibility against the prior wave avoids an
// ordering difference based on where a newly unblocked task happened to
// appear in its old batch.
//
// The rank is a reading order, so task claims still use the current
// database states. Recorded positions remain useful tie breakers and need
// no rewrite when a later amendment adds a prerequisite. Keep completed
// tasks in the graph because their outgoing edges continue to describe
// implementation and evidence requirements.
//
// Every iteration assigns at least one rank or reports a cycle. The
// dependency loader has already checked that all endpoint IDs exist,
// so the absence of a wave indicates a cycle rather than a dangling
// reference. This check also validates the proposed live amendment
// while its transaction can still roll back.
package main

import (
	"database/sql"
	"fmt"
)

func schedule(tx *sql.Tx) (map[string]int, error) {
	ids, err := stringsByRow(tx, "SELECT id FROM tasks ORDER BY serial_order")
	if err != nil {
		return nil, err
	}
	graph, err := dependencies(tx, ids)
	if err != nil {
		return nil, err
	}
	return orderTasks(ids, graph)
}

func orderTasks(ids []string, graph map[string][]string) (map[string]int, error) {
	rank := make(map[string]int, len(ids))
	for len(rank) != len(ids) {
		wave := available(ids, graph, rank)
		if len(wave) == 0 {
			return nil, fmt.Errorf("ledger prerequisites contain a cycle: %v", cyclePath(ids, graph))
		}
		for _, id := range wave {
			rank[id] = len(rank) + 1
		}
	}
	return rank, nil
}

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

// Report the actual cycle instead of all the downstream tasks it blocked.
func cyclePath(ids []string, graph map[string][]string) []string {
	visited := map[string]bool{}
	active := map[string]int{}
	var path []string
	var visit func(string) []string
	visit = func(id string) []string {
		if start, ok := active[id]; ok {
			return append(path[start:], id)
		}
		if visited[id] {
			return nil
		}
		visited[id] = true
		active[id] = len(path)
		path = append(path, id)
		for _, dep := range graph[id] {
			if cycle := visit(dep); len(cycle) > 0 {
				return cycle
			}
		}
		delete(active, id)
		path = path[:len(path)-1]
		return nil
	}
	for _, id := range ids {
		if cycle := visit(id); len(cycle) > 0 {
			return cycle
		}
	}
	return nil
}
