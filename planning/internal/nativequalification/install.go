// Install constructs the amendment from the current ledger under the
// caller's reserved write transaction. On first application, select the
// pinned UC02 descriptors and validate both platform targets before
// inserting any rows. A conflicting state aborts this command with the
// original ledger intact.
//
// The marker identifies the planned definitions and links. On replay,
// recompute the digest and inspect the installed state before accepting
// a no-op. This allows normal claim and completion progress while
// detecting altered evidence scope, missing edges, or different task
// definitions. The caller validates the full graph and commits once.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// amendmentResult reports the stable amendment digest and rows inserted by
// this call; replay returns zero additions and leaves progressed tasks intact.
type amendmentResult struct {
	AmendmentSHA256    string `json:"amendment_sha256"`
	TasksAdded         int    `json:"tasks_added"`
	PrerequisitesAdded int    `json:"prerequisites_added"`
	Installed          bool   `json:"installed"`
}

// Install plans the receipt tasks, applies them atomically inside the caller's
// transaction, or verifies an exact replay after legitimate task progress.
// The caller owns BEGIN IMMEDIATE, graph checks, commit, and output publication.
func Install(tx *sql.Tx) (amendmentResult, error) {
	if tx == nil {
		return amendmentResult{}, fmt.Errorf("native qualification requires an active transaction")
	}
	marker, replay, err := readAmendmentMarker(tx)
	if err != nil {
		return amendmentResult{}, err
	}
	plan, err := loadPlan(tx, replay)
	if err != nil {
		return amendmentResult{}, err
	}
	digest, err := hashPlan(plan)
	if err != nil {
		return amendmentResult{}, err
	}
	if replay {
		if marker != digest {
			return amendmentResult{}, fmt.Errorf("native qualification conflict: amendment digest diverged")
		}
		if err := verifyInstalled(tx, plan); err != nil {
			return amendmentResult{}, err
		}
		return amendmentResult{AmendmentSHA256: digest}, nil
	}
	if err := applyPlan(tx, plan, digest); err != nil {
		return amendmentResult{}, err
	}
	return amendmentResult{AmendmentSHA256: digest, TasksAdded: len(plan.Targets), PrerequisitesAdded: edgeAdditions(plan), Installed: true}, nil
}
