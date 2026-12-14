package main

import (
	"database/sql"
)

func (p *graphPlan) reviewReceipts(tx *sql.Tx, s snapshot) error {
	ids, err := stringsByRow(tx, "SELECT id FROM plan_receipts ORDER BY id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := p.recheck(tx, id, s); err != nil {
			return err
		}
	}
	return nil
}
