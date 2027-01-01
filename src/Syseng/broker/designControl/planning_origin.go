package designcontrol

import api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

func (f *StandaloneFinal) planningOrigin(point string, origin api.DecisionRoute, revision string) bool {
	current := f.Settings.PolicyRevision
	expected := RouteDecision(f.Settings, WorkspaceCheck{Point: point, PolicyRevision: current, WithinScope: true, Outcome: api.UC01OutcomeAccepted})
	return expected != api.DecisionRouteBlocked && validOrigin(origin, expected, revision, current)
}

func (f *StandaloneFinal) approvedPlanningStages() bool {
	for _, r := range f.History {
		if r.Status != "approved" {
			continue
		}
		origin := api.DecisionRouteHumanReview
		if r.Reviewer == "automatic" {
			origin = api.DecisionRouteAutomatic
		}
		if !f.planningOrigin(r.Stage, origin, r.PolicyRevision) {
			return false
		}
	}
	return true
}
