// Build a complete proposed delta before writing to the shared ledger.
// The ledger already contains both full platform verification tasks.
// The proposal binds their unchanged definitions, the approved UC02
// selection and the existing graph to two new receipt checks. A planner
// can reject a conflict on either platform without leaving the other
// platform partly installed.
//
// The copied prerequisites tell each new receipt check what must exist
// to run native verification. The expected full edges add that check as
// the final prerequisite. Keep both views in the plan so verification
// can establish which obligations belong to the original task and which
// ones were inserted.
//
// The same planning function supplies first application and replay.
// For a retry use the installed coordinates of the receipt rows, since
// other legitimate amendments may have appended tasks since installation.
// Reconstruct immutable definitions on both paths and compare the
// result before accepting the replay marker.
package nativequalification

import (
	"database/sql"
	"fmt"
)

type plannedTask struct {
	ID                string `json:"id"`
	Label             string `json:"label"`
	WorkItem          string `json:"work_item"`
	Batch             int64  `json:"batch"`
	BatchPosition     int64  `json:"batch_position"`
	SerialOrder       int64  `json:"serial_order"`
	Outcome           string `json:"outcome"`
	ModelElements     string `json:"model_elements"`
	VerificationCases string `json:"verification_cases"`
	VerificationTests string `json:"verification_tests"`
	Phase             string `json:"phase"`
}

type plannedTarget struct {
	Target              Target
	FullDefinition      taskDefinition
	Receipt             plannedTask
	CopiedPrerequisites []prerequisite
	ExpectedFullEdges   []prerequisite
}

type installPlan struct {
	ModelRevision string
	Targets       []plannedTarget
}

// loadPlan combines immutable source records with new or persisted positions.
// The same derived plan feeds first install and replay verification.
func loadPlan(tx *sql.Tx, replay bool) (installPlan, error) {
	modelRevision, err := metadataValue(tx, "model_revision")
	if err != nil {
		return installPlan{}, err
	}
	if !lowerSHA256(modelRevision) {
		return installPlan{}, fmt.Errorf("native qualification conflict: invalid pinned model revision")
	}
	selection, err := loadUC02Selection(tx)
	if err != nil {
		return installPlan{}, err
	}
	positions, err := placement(tx, replay)
	if err != nil {
		return installPlan{}, err
	}
	plan := installPlan{ModelRevision: modelRevision, Targets: make([]plannedTarget, 0, len(Targets))}
	for index, target := range Targets {
		item, err := planTarget(tx, target, selection, positions[index], replay)
		if err != nil {
			return installPlan{}, err
		}
		plan.Targets = append(plan.Targets, item)
	}
	return plan, nil
}
