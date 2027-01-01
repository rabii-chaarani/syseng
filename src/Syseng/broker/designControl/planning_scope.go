package designcontrol

import (
	"maps"
	"slices"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ValidatedDesign identifies the exact active final checkpoint, including
// scenario names for UC02. Different schedules can exercise the same scenario.
type ValidatedDesign struct {
	Engineer                          api.AuthenticatedCaller
	DesignID, Checkpoint, Fingerprint string
	Start                             api.StartPlanning
}

func (d ValidatedDesign) ForEngineer(c api.AuthenticatedCaller) bool {
	return d.Engineer == c && identified(d.DesignID, d.Checkpoint, d.Fingerprint, d.Start.ModelRevision) && len(d.Start.ScenarioSelections) > 0
}

func (f *StandaloneFinal) planningScope() (ValidatedDesign, error) {
	var none ValidatedDesign
	q, c := f.Qualification, f.Current
	if len(c.Outcomes) != len(q.Scenarios) {
		return none, errStandalone
	}
	start := api.StartPlanning{ModelRevision: q.Revision}
	for i, s := range q.Scenarios {
		if !maps.Equal(c.Outcomes[i], s.Expected) {
			return none, errStandalone
		}
		if !slices.Contains(start.ScenarioSelections, s.Name) {
			start.ScenarioSelections = append(start.ScenarioSelections, s.Name)
		}
	}
	return ValidatedDesign{Engineer: c.Reviewer, DesignID: q.Design, Checkpoint: c.Key, Fingerprint: c.Assembly, Start: start}, nil
}
