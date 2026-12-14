// Select the accepted definitions from the same snapshot as the amendment.
// Legacy endpoint aggregates are identified by the actual Red and child Green edges.
package main

import (
	"database/sql"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

func taskSubtaskSources(tx *sql.Tx) ([]tasksubtasks.Source, error) {
	return queryRows(tx, scanSubtaskSource, `SELECT parent.id,parent.label,coalesce(parent.phase,''),coalesce(parent.implementation_task,''),
		parent.outcome,coalesce(parent.expected_behavior,''),parent.verification_cases,coalesce(parent.verification_tests,''),
		coalesce(parent.phase,'')='green' AND parent.id=parent.work_item||'.implement'
		AND EXISTS (SELECT 1 FROM prerequisites edge JOIN tasks red ON red.id=edge.prerequisite_id
			WHERE edge.task_id=parent.id AND red.phase='red' AND red.implementation_task=parent.id)
		AND EXISTS (SELECT 1 FROM prerequisites edge JOIN tasks child ON child.id=edge.prerequisite_id
			WHERE edge.task_id=parent.id AND child.phase='green'
			AND instr(child.id,parent.work_item||'.port.')=1 AND substr(child.id,-10)='.implement')
		FROM tasks parent ORDER BY parent.serial_order,parent.id`)
}
