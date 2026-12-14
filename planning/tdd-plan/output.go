// The generated envelope ties task positions to the exact original
// inputs. Hash the raw plan and scaffold bytes because their recorded
// checksums identify files, including formatting, in the shared ledger.
// The revision separately identifies the frozen model used by OpenSysML.
// A task's JSON retains fields passed through from the architecture plan.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

type generatedPlan struct {
	ModelRevision              string                     `json:"modelRevision"`
	BasePlanSHA256             string                     `json:"basePlanSha256"`
	VerificationScaffoldSHA256 string                     `json:"verificationScaffoldSha256"`
	OrderedKeys                []string                   `json:"orderedKeys"`
	ParallelBatches            [][]string                 `json:"parallelBatches"`
	Tasks                      map[string]json.RawMessage `json:"tasks"`
	BehaviorObligations        []discovery.Obligation     `json:"behaviorObligations,omitempty"`
	// Subtasks augments the scheduled parents when explicitly enabled.
	Subtasks map[string][]tasksubtasks.Step `json:"subtasks,omitempty"`
}

func assemblePlan(revision string, base, scaffold []byte, tasks map[string]*taskRecord, linear []string, batches [][]string) (generatedPlan, error) {
	output, err := annotateTasks(tasks, linear, batches)
	if err != nil {
		return generatedPlan{}, err
	}
	baseHash, scaffoldHash := sha256.Sum256(base), sha256.Sum256(scaffold)
	return generatedPlan{
		ModelRevision: revision, BasePlanSHA256: hex.EncodeToString(baseHash[:]),
		VerificationScaffoldSHA256: hex.EncodeToString(scaffoldHash[:]),
		OrderedKeys:                linear, ParallelBatches: batches, Tasks: output,
	}, nil
}
