package designcontrol

import api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

// Reopened reviews invalidate automatic decisions. An unrelated policy change
// does not invalidate a prior human approval of the same revision.
func (f *StandaloneFinal) planningPolicyCurrent() bool {
	c := f.Current
	if f.History[0].PolicyRevision == "" {
		return f.Settings.PolicyRevision == "" && c.PolicyRevision == ""
	}
	if c.FinalOrigin == api.DecisionRouteAutomatic && !assessed(f.Qualification) {
		return false
	}
	if !f.planningOrigin("Scenario agreement", c.ScenarioOrigin, c.ScenarioPolicyRevision) || !f.planningOrigin("Final validation", c.FinalOrigin, c.PolicyRevision) {
		return false
	}
	return f.approvedPlanningStages()
}
