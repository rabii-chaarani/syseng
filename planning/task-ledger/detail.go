// The detailed view combines a task with its immediate prerequisites, the
// paired TDD row, and the recorded ledger pins. Assemble the fields within
// one transaction so the displayed prerequisite states describe the same
// snapshot as the task. A coordinator still supplies the approved checkout
// for the specific slice before making a claim.
//
// The original native verifier outcome remains available for audit.
// Its effective instruction uses the artifact frozen by the platform
// receipt check. This makes the executable handoff agree with the build
// identity required at completion. Keep the original database record and
// the visible instruction distinct through the recorded-outcome field.
package main

import (
	"database/sql"
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

type taskView struct {
	Brief *acceptance.Brief `json:"acceptance,omitempty"`
	taskSummary
	Outcome            string         `json:"outcome"`
	RecordedOutcome    string         `json:"recorded_outcome,omitempty"`
	ModelElements      []string       `json:"model_elements"`
	VerificationCases  []string       `json:"verification_cases"`
	ImplementationTask *string        `json:"implementation_task"`
	ExpectedBehavior   *string        `json:"expected_behavior"`
	VerificationTests  *string        `json:"verification_tests"`
	Prerequisites      []prerequisite `json:"prerequisites"`
	PairedTask         *string        `json:"paired_task"`
	ModelRevision      string         `json:"model_revision"`
	PlanSHA256         string         `json:"plan_sha256"`
}

func taskDetail(tx *sql.Tx, id string) (taskView, error) {
	task, err := readTask(tx, id)
	if err != nil {
		return task, err
	}
	for _, target := range nativequalification.Targets {
		if id == target.Full {
			task.RecordedOutcome = task.Outcome
			task.Outcome = nativequalification.FullOutcome(task.Outcome)
		}
	}
	if task.Prerequisites, err = taskPrerequisites(tx, id); err != nil {
		return task, err
	}
	if task.PairedTask, err = pairedTask(tx, task); err != nil {
		return task, err
	}
	plan, err := metadata(tx)
	task.ModelRevision, task.PlanSHA256 = plan["model_revision"], plan["plan_sha256"]
	if err != nil {
		return task, err
	}
	err = annotate(tx, &task.taskSummary)
	return task, err
}
