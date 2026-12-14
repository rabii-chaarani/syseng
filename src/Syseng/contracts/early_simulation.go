package contracts

import "strings"

const EarlySimulationOperation = "simulate-early"

func (request RequestEarlySimulation) HasSelection() bool {
	revision := request.Revision
	return strings.TrimSpace(revision.StageName) != "" &&
		strings.TrimSpace(revision.RevisionKey) != "" &&
		strings.TrimSpace(revision.Fingerprint) != "" &&
		strings.TrimSpace(request.ScenarioId) != ""
}

type EarlySimulationEnvelope struct {
	Operation string                 `json:"operation"`
	Request   RequestEarlySimulation `json:"request"`
}
