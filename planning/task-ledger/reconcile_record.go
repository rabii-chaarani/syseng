package main

import (
	"database/sql"
	"encoding/json"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func recordProof(tx *sql.Tx, r request, t taskView, s snapshot) error {
	for _, target := range nativequalification.Targets {
		if r.task == target.Full || r.task == target.Receipt {
			return nativequalification.ValidateCompletion(tx, r.task, r.evidence)
		}
	}
	phase, err := evidencePhase(tx, t)
	if err != nil {
		return err
	}
	if err := checkReceipt(tx, t, phase, r.evidence, r.redEvidence, s); err != nil {
		return err
	}
	var proof proofHeader
	if err = json.Unmarshal([]byte(r.evidence), &proof); err != nil {
		return err
	}
	if err := verifyTaskSource(s, proof); err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO plan_receipts VALUES(?,?,?,?)", t.ID, scopeHash(s, t.WorkItem), fingerprint([]byte(r.evidence)), r.redEvidence)
	return err
}
