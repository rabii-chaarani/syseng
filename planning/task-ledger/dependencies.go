// The graph includes every task, including completed work and disconnected
// tasks. Construct its vertices first so a missing endpoint can be reported
// as a broken ledger reference before scheduling begins. Foreign keys on
// new writes protect normal operation. Existing files can still contain
// edges created by a client that disabled those checks.
//
// The input task IDs arrive in recorded serial order, and each task's
// prerequisites retain their stored positions. That ordering makes errors
// and tie breaks reproducible across SQLite read snapshots. Checking
// references here also prevents an invalid missing vertex from being
// reported as a dependency cycle.
package main

import (
	"database/sql"
	"fmt"
)

func dependencies(tx *sql.Tx, ids []string) (map[string][]string, error) {
	edges, err := queryRows(tx, func(row scanner) (edge [2]string, err error) {
		err = row.Scan(&edge[0], &edge[1])
		return edge, err
	}, "SELECT task_id,prerequisite_id FROM prerequisites ORDER BY task_id,position")
	if err != nil {
		return nil, err
	}
	graph := make(map[string][]string, len(ids))
	for _, id := range ids {
		graph[id] = nil
	}
	for _, edge := range edges {
		if err := addDependency(graph, edge); err != nil {
			return nil, err
		}
	}
	return graph, nil
}

func addDependency(graph map[string][]string, edge [2]string) error {
	task, required := edge[0], edge[1]
	if _, exists := graph[task]; !exists {
		return fmt.Errorf("unknown task %q in prerequisites", task)
	}
	if _, exists := graph[required]; !exists {
		return fmt.Errorf("unknown prerequisite %q for %s", required, task)
	}
	graph[task] = append(graph[task], required)
	return nil
}
