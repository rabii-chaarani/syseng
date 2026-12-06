// Package tasksubtasks projects ordered work from the approved parent scope.
// The planner and ledger use these same records so the instructions agree
// across the plan and a later ledger snapshot.
package tasksubtasks

import (
	"encoding/json"
	"strings"
)

// Source contains scope and test references. Ownership, state, and evidence
// belong to the parent, so agent progress leaves the generated groups stable.
type Source struct {
	ID, Label, Phase, ImplementationTask, Outcome, ExpectedBehavior string
	VerificationCases                                               []string
	VerificationTests                                               json.RawMessage
	EndpointAggregate                                               bool `json:"-"`
}

// Step defines work within a parent claim. A linked Red and Green identify
// the same scoped observation. Prerequisites record order without duplicating
// the parents' dispatch records.
type Step struct {
	ID               string   `json:"id"`
	Label            string   `json:"label"`
	Acceptance       string   `json:"acceptance"`
	VerificationCase string   `json:"verification_case,omitempty"`
	FixturePath      string   `json:"fixture_path,omitempty"`
	PairedTask       string   `json:"paired_task,omitempty"`
	Prerequisites    []string `json:"prerequisites,omitempty"`
}

// behavior reads the Red criterion from the field that declares it in both formats.
func (s Source) behavior() string {
	if s.Phase == "red" && strings.TrimSpace(s.ExpectedBehavior) != "" {
		return s.ExpectedBehavior
	}
	return s.Outcome
}

func (s Source) implementationID() string {
	if s.Phase == "red" && s.ImplementationTask != "" {
		return s.ImplementationTask
	}
	return s.ID
}

// stepID keeps a stable scope suffix before the existing Red phase suffix.
func (s Source) stepID(scope string) string {
	id := s.implementationID() + "." + scope
	if s.Phase == "red" {
		return id + ".red"
	}
	return id
}
