package main

import (
	"database/sql"
	"fmt"
)

func checkStagePrerequisites(tx *sql.Tx, t taskView, stage string) error {
	if stage == "draft" {
		return nil
	}
	if err := checkComponentProof(tx, t); err != nil {
		return err
	}
	if stage == "release" {
		full, err := taskDetail(tx, "Syseng.integrated-evidence")
		if err != nil {
			return err
		}
		if full.State != "completed" || eligible(full.taskSummary) != nil {
			return fmt.Errorf("release requires current integrated evidence")
		}
	}
	return nil
}
