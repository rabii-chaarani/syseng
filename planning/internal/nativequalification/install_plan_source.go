// The shared database records the original Planning UC02 Red and the
// full scaffold entries from that approved snapshot. Use those records as
// the live amendment's case source. The current checkout may contain an
// unrelated or later model revision and is not a substitute for the
// ledger's pinned scope.
//
// Check the stored case membership separately from the scaffold payload.
// A descriptor must have its approved case ID, and the Red row must
// actually own that case. This keeps the task trace and test payload
// consistent when a historical export is incomplete or malformed.
//
// Preserve the chosen descriptor objects rather than regenerating their
// locations from the working tree. The immutable receipt rows get these
// objects verbatim as JSON data and add the owning task's UC02 model trace
// to the platform references. Stable case order also lets repeat
// installation recognize equivalent placement without updating rows.
//
// Selection does not execute any product check or decide a qualification
// verdict. The native receipt task gathers that evidence on the approved
// build when its platform prerequisites are complete.
package nativequalification

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

type uc02Selection struct {
	ModelElements []string
	Cases         []byte
	Tests         []byte
}

// loadUC02Selection reads the completed pinned Red task, then selects only the
// three required UC02 descriptors while preserving all of their full records.
func loadUC02Selection(tx *sql.Tx) (uc02Selection, error) {
	planning, err := loadTask(tx, "Planning.UC02.red")
	if err != nil {
		return uc02Selection{}, err
	}
	if planning.State != "completed" {
		return uc02Selection{}, fmt.Errorf("native qualification conflict: Planning.UC02.red is not completed")
	}
	caseIDs, err := requiredCaseIDs(planning.VerificationCases)
	if err != nil {
		return uc02Selection{}, err
	}
	var records []json.RawMessage
	if err := json.Unmarshal([]byte(planning.VerificationTests), &records); err != nil {
		return uc02Selection{}, fmt.Errorf("native qualification conflict: invalid pinned UC02 verification tests: %w", err)
	}
	selected, err := SelectCases(records)
	if err != nil {
		return uc02Selection{}, fmt.Errorf("native qualification conflict: %w", err)
	}
	elements, err := stringList(planning.ModelElements, "Planning.UC02.red model elements")
	if err != nil {
		return uc02Selection{}, err
	}
	casesJSON, err := json.Marshal(caseIDs)
	if err != nil {
		return uc02Selection{}, fmt.Errorf("encode selected UC02 verification cases: %w", err)
	}
	testsJSON, err := json.Marshal(selected)
	if err != nil {
		return uc02Selection{}, fmt.Errorf("encode selected UC02 verification tests: %w", err)
	}
	return uc02Selection{ModelElements: elements, Cases: casesJSON, Tests: testsJSON}, nil
}
