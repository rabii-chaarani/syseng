package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func (p *graphPlan) recheck(tx *sql.Tx, id string, s snapshot) error {
	t, err := taskDetail(tx, id)
	if err != nil {
		return err
	}
	if t.Evidence == nil {
		return fmt.Errorf("missing recorded evidence for %s", id)
	}
	var scope, digest, prior string
	if err = tx.QueryRow("SELECT scope,digest,prior FROM plan_receipts WHERE id=?", id).Scan(&scope, &digest, &prior); err != nil {
		return err
	}
	if fingerprint([]byte(*t.Evidence)) != digest {
		return fmt.Errorf("changed historical receipt %s", id)
	}
	var header struct{ Phase string }
	if err = json.Unmarshal([]byte(*t.Evidence), &header); err != nil {
		return err
	}
	if (header.Phase != "red" && scope != scopeHash(s, t.WorkItem)) || checkReceipt(tx, t, header.Phase, *t.Evidence, prior, s) != nil {
		p.requireProof(id, "Reverify invalidated evidence for "+id, s)
	}
	return nil
}
