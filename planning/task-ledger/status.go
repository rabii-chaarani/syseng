// Status answers two separate questions from a single read snapshot.
// The row counts describe the live ledger, and the plan pins identify the
// source material that produced it. Keep the original plan digest visible
// for past handoffs even after later edges have been installed.
//
// Namespaced amendment digests identify the exact changes reported by
// the mutating command. Surfacing them separately lets a coordinator
// compare the result of a rehearsal or retry with the live ledger at a
// glance. A ledger created before amendment tracking can still report
// its plan and counts without any amendment metadata. The readiness
// number comes from the dispatcher view, including after a new gate.
package main

import (
	"database/sql"
	"strings"
)

func ledgerStatus(tx *sql.Tx) (map[string]any, error) {
	plan, err := metadata(tx)
	if err != nil {
		return nil, err
	}
	tasks, err := summaries(tx)
	if err != nil {
		return nil, err
	}
	ready, err := stringsByRow(tx, "SELECT id FROM ready_tasks")
	if err != nil {
		return nil, err
	}
	counts, batches := summarize(tasks, ready)
	result := map[string]any{"model_revision": plan["model_revision"], "plan_sha256": plan["plan_sha256"],
		"total": len(tasks), "states": counts, "ready": len(ready), "batches": batches}
	if base, exists := plan["base_plan_sha256"]; exists {
		result["base_plan_sha256"] = base
	}
	result["amendments"] = amendments(plan)
	return result, nil
}

func amendments(plan map[string]string) map[string]string {
	result := map[string]string{}
	for name, digest := range plan {
		if strings.HasPrefix(name, "amendment.") {
			result[name] = digest
		}
	}
	return result
}
