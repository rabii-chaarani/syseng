package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

func (p *graphPlan) enroll(tx *sql.Tx, n node) error {
	id := n.ID
	if p.retained[id] {
		return restoreNode(tx, n)
	}
	red := n.Kind == "red"
	phase := n.Kind
	var pair any
	if red {
		pair = strings.TrimSuffix(id, ".red")
	} else if phase != "green" {
		phase = "verification"
	}
	cases, err := json.Marshal(n.Cases)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,model_elements,verification_cases,phase,implementation_task,expected_behavior,verification_tests)
 SELECT ?,?,?,coalesce(max(batch),0)+1,1,coalesce(max(serial_order),0)+1,?,'[]',?,?,?,?,'[]' FROM tasks`, id, n.Kind+" "+n.Parent, n.Owner, n.Outcome, string(cases), phase, pair, n.Outcome)
	if err != nil {
		return fmt.Errorf("enroll %s: %w", id, err)
	}
	_, err = tx.Exec("INSERT INTO plan_nodes VALUES(?,?,?,?,1)", id, n.Parent, n.Kind, n.Identity)
	p.report.Added = append(p.report.Added, id)
	return err
}
