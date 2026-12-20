package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/gates"
)

func checkReceipt(tx *sql.Tx, t taskView, phase, evidence, redReplay string, s snapshot) error {
	prior, err := redProof(tx, t, phase, redReplay)
	if err != nil {
		return err
	}
	if err := gates.Validate(phase, evidence, prior); err != nil {
		return err
	}
	var proof proofHeader
	if err := json.Unmarshal([]byte(evidence), &proof); err != nil {
		return err
	}
	scope := t.ID
	if phase == "red" && t.ImplementationTask != nil {
		scope = *t.ImplementationTask
	}
	if proof.Scope.ID != scope || !receiptModel(tx, t, phase, evidence, proof, s) {
		return fmt.Errorf("receipt must match scope %s and model %s", scope, s.Approved["revision"])
	}
	return checkBoundary(t, phase, evidence, proof)
}
