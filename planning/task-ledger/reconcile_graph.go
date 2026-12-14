package main

import (
	"database/sql"
	"encoding/json"
	"maps"
	"slices"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

type graphPlan struct {
	tasks        map[string]taskSummary
	dependencies map[string][]string
	nodes        map[string]node
	edges        map[[2]string]string
	retained     map[string]bool
	report       planReport
}

// Read a single ledger snapshot before applying any inferred links.
func newGraph(tx *sql.Tx) (*graphPlan, []discovery.Task, error) {
	p := &graphPlan{
		tasks:    make(map[string]taskSummary),
		nodes:    make(map[string]node),
		edges:    make(map[[2]string]string),
		retained: make(map[string]bool),
	}
	p.report.Reasons = map[string]string{}
	raw, err := summaries(tx)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]string, 0, len(raw))
	for _, t := range raw {
		p.tasks[t.ID] = t
		ids = append(ids, t.ID)
	}
	p.dependencies, err = dependencies(tx, ids)
	if err != nil {
		return nil, nil, err
	}
	base, err := queryRows(tx, scanBaseTask, "SELECT id,work_item,phase,verification_cases FROM tasks WHERE id NOT IN (SELECT id FROM plan_nodes) ORDER BY id")
	p.report.Original = len(base)
	return p, base, err
}

// Generated rows never become inputs to the next discovery pass.
func scanBaseTask(row scanner) (t discovery.Task, err error) {
	var cases string
	err = row.Scan(&t.ID, &t.Group, &t.Phase, &cases)
	if err == nil {
		err = json.Unmarshal([]byte(cases), &t.Cases)
	}
	return t, err
}

func sortedIDs[T any](m map[string]T) []string {
	return slices.Sorted(maps.Keys(m))
}
