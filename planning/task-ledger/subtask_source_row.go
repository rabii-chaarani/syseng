// Decode the ledger's case references as an array. Fixture evidence still
// accepts the historical text field, so only the generator interprets its
// known descriptors. The parent continues to carry all recorded evidence.
// The aggregate flag describes the original edges without rewriting labels.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

func scanSubtaskSource(row scanner) (source tasksubtasks.Source, err error) {
	var cases, tests string
	err = row.Scan(&source.ID, &source.Label, &source.Phase, &source.ImplementationTask,
		&source.Outcome, &source.ExpectedBehavior, &cases, &tests, &source.EndpointAggregate)
	if err != nil {
		return source, err
	}
	if err := json.Unmarshal([]byte(cases), &source.VerificationCases); err != nil || source.VerificationCases == nil {
		return source, fmt.Errorf("task %s verification_cases are corrupt", source.ID)
	}
	source.VerificationTests = json.RawMessage(tests)
	source.Outcome = subtaskOutcome(source.ID, source.Outcome)
	return source, nil
}
