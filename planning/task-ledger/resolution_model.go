package main

import "database/sql"

// A reviewed exception concerns one resolution receipt. Delivery and
// ordinary task evidence keep the existing lineage approval.
func receiptModel(tx *sql.Tx, task taskView, phase, raw string, proof proofHeader, s snapshot) bool {
	if phase != "resolution" {
		return acceptsModel(tx, task.ID, proof.Model.SHA256, s)
	}
	hold, err := resolutionRecord(tx, "required", task.ID)
	grant, grantErr := resolutionRecord(tx, "approved", task.ID)
	if err == sql.ErrNoRows && grantErr == sql.ErrNoRows {
		return acceptsModel(tx, task.ID, proof.Model.SHA256, s)
	}
	if err != nil || grantErr != nil {
		return false
	}
	return currentResolution(tx, task, proof, hold, grant, raw)
}

func resolutionRecord(tx *sql.Tx, kind, id string) (string, error) {
	var v string
	err := tx.QueryRow("SELECT value FROM metadata WHERE name=?", kind+".managedVM.R2."+id).Scan(&v)
	return v, err
}
