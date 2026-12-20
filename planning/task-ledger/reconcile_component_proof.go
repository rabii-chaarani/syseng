package main

import (
	"database/sql"
	"fmt"
)

func checkComponentProof(tx *sql.Tx, t taskView) error {
	component := canonicalComponent(t.WorkItem) + ".check"
	var verified int
	switch t.WorkItem {
	case "PlanGenerator", "GoCompiler", "Traceability", "DevBaseline", "GoVerification":
		component = t.ID
	case "Syseng":
		component = "Syseng.integrated-evidence"
	case "MacOSAppleSilicon", "WindowsX64":
		component = t.WorkItem + ".verify"
	}
	if err := tx.QueryRow("SELECT count(*) FROM tasks WHERE id=? AND state='completed' AND id NOT IN (SELECT id FROM plan_pending)", component).Scan(&verified); err != nil {
		return err
	}
	if verified != 1 {
		return fmt.Errorf("merge requires %s", component)
	}
	return nil
}
