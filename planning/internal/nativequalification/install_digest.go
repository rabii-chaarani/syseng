// Bind the amendment to reviewed task definitions and edge positions.
// Include the pinned model and the selected case descriptors. Task state,
// owner and timing are execution data, so changes to those fields do not
// invalidate an exact replay of the scheduled work.
package nativequalification

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type digestTarget struct {
	FullID              string         `json:"full_id"`
	ReceiptID           string         `json:"receipt_id"`
	Source              taskDefinition `json:"source"`
	Receipt             plannedTask    `json:"receipt"`
	CopiedPrerequisites []prerequisite `json:"copied_prerequisites"`
	ExpectedFullEdges   []prerequisite `json:"expected_full_edges"`
}

// hashPlan binds the stable source definitions and generated graph to one
// namespaced marker; transient task state and completion evidence are excluded.
func hashPlan(plan installPlan) (string, error) {
	targets := make([]digestTarget, 0, len(plan.Targets))
	for _, item := range plan.Targets {
		targets = append(targets, digestTarget{
			FullID: item.Target.Full, ReceiptID: item.Target.Receipt,
			Source: item.FullDefinition, Receipt: item.Receipt,
			CopiedPrerequisites: item.CopiedPrerequisites,
			ExpectedFullEdges:   item.ExpectedFullEdges,
		})
	}
	data, err := json.Marshal(struct {
		Key     string         `json:"key"`
		Model   string         `json:"model_revision"`
		Targets []digestTarget `json:"targets"`
	}{Key: AmendmentKey, Model: plan.ModelRevision, Targets: targets})
	if err != nil {
		return "", fmt.Errorf("encode native qualification amendment: %w", err)
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}
