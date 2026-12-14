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
			return nil, fmt.Errorf("ledger prerequisites contain a cycle: %v", cyclePath(ids, graph, rank))
		}
		for _, id := range wave {
			rank[id] = len(rank) + 1
		}
	}
	return rank, nil
}
