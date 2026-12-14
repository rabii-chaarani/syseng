package main

import (
	"database/sql"
	"fmt"
)

func validateDelivery(tx *sql.Tx, r request, s snapshot) (any, error) {
	t, err := taskDetail(tx, r.task)
	if err != nil {
		return nil, err
	}
	if t.State != "completed" {
		return nil, fmt.Errorf("incomplete acceptance for %s", t.ID)
	}
	if err = eligible(t.taskSummary); err != nil {
		return nil, err
	}
	if err := validateStageProof(tx, t, r, s); err != nil {
		return nil, err
	}
	if err := checkStagePrerequisites(tx, t, r.stage); err != nil {
		return nil, err
	}
	return map[string]string{"stage": r.stage, "task": r.task, "head": r.head, "base": r.base, "receipt": fingerprint([]byte(r.evidence))}, nil
}
