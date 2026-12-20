// An older parent can be viewed before installation or between appends.
// Decode only its own group so inspecting one task needs one group lookup.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

func taskSubtaskSteps(tx *sql.Tx, id string) ([]tasksubtasks.Step, error) {
	definition, exists, err := readTaskSubtaskForShow(tx, id)
	if err != nil || !exists {
		return nil, err
	}
	var steps []tasksubtasks.Step
	if err := json.Unmarshal([]byte(definition), &steps); err != nil || len(steps) == 0 {
		return nil, fmt.Errorf("task %s has corrupt subtask definition", id)
	}
	return steps, nil
}
