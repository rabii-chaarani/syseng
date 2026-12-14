package main

import (
	"database/sql"
	"fmt"
)

// The outgoing active version owns the claim. Do not revive the owner of
// a retired version after a release. History keeps the transfer provenance.
func (p *graphPlan) transfer(tx *sql.Tx, old, next string) error {
	from, to := p.tasks[old], p.tasks[next]
	if to.State == "completed" {
		return nil
	}
	if from.State != "claimed" {
		_, err := tx.Exec("UPDATE tasks SET state='pending',agent=NULL,updated_at=NULL WHERE id=? AND state='claimed'", next)
		return err
	}
	if from.Agent == nil {
		return fmt.Errorf("missing owner of %s", old)
	}
	_, err := tx.Exec("UPDATE tasks SET state='claimed',agent=?,updated_at=? WHERE id=? AND state IN ('pending','claimed')", *from.Agent, from.UpdatedAt, next)
	return err
}
