package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/gates"
)

func validateStageProof(tx *sql.Tx, t taskView, r request, s snapshot) error {
	if err := gates.Validate(r.stage, r.evidence, ""); err != nil {
		return err
	}
	var proof proofHeader
	if err := json.Unmarshal([]byte(r.evidence), &proof); err != nil {
		return err
	}
	if proof.Scope.ID != t.ID || proof.Source.Revision != r.head || !acceptsModel(tx, t.ID, proof.Model.SHA256, s) {
		return fmt.Errorf("stale delivery receipt for %s", t.ID)
	}
	if r.stage == "draft" && proof.Draft.Base != r.base {
		return fmt.Errorf("draft base differs from approved base")
	}
	if err := verifyDeliveryModel(s.Root, r, proof); err != nil {
		return err
	}
	if err := checkRevisionPair(s.Root, r, proof); err != nil {
		return err
	}
	return nil
}
