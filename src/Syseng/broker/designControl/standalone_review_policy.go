package designcontrol

import (
	"slices"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func assessed(q st.Qualification) bool {
	a, s := q.ArchitectureAssessment, q.SimplicityAssessment
	return a != nil && s != nil && identified(q.ExpectedTrace, a.Query, s.Query) &&
		a.Query != s.Query && a.Verdict == "pass" && s.Verdict == "pass" &&
		slices.Contains(q.Queries, a.Query) && slices.Contains(q.Queries, s.Query)
}

// A previously recorded human decision survives removal of its review point.
func validOrigin(origin, expected api.DecisionRoute, recorded, current string) bool {
	return recorded != "" && (origin == expected || recorded != current && origin == api.DecisionRouteHumanReview)
}

// Resolve both decisions before checks or prompts. Existing pilot histories
// always require a protected reviewer, regardless of workspace defaults.
func (f *StandaloneFinal) reviewRoutes() (api.DecisionRoute, api.DecisionRoute, error) {
	c, revision := f.Current, f.Settings.PolicyRevision
	if c.Key != "" && (c.Reviewer != f.Reviewer || c.Assembly != f.Qualification.Fingerprint) {
		return "", "", errStandalone
	}
	if f.History[0].PolicyRevision == "" {
		if f.Prompt == nil || c.PolicyRevision != "" || revision != "" {
			return "", "", errStandalone
		}
		return api.DecisionRouteHumanReview, api.DecisionRouteHumanReview, nil
	}
	route := func(point string) api.DecisionRoute {
		return RouteDecision(f.Settings, WorkspaceCheck{Point: point, PolicyRevision: revision, WithinScope: true, Outcome: api.UC01OutcomeAccepted})
	}
	scenario, final := route("Scenario agreement"), route("Final validation")
	if scenario == api.DecisionRouteBlocked || final == api.DecisionRouteBlocked {
		return "", "", errStandalone
	}
	confirmed := c.Phase == "complete" && c.FinalOrigin == api.DecisionRouteHumanReview
	if final == api.DecisionRouteAutomatic && !confirmed && !assessed(f.Qualification) {
		return "", "", errStandalone
	}
	if c.Key != "" && !currentDecisionRoutes(c, scenario, final, revision) {
		return "", "", errStandalone
	}
	return scenario, final, nil
}

func currentDecisionRoutes(c st.Checkpoint, scenario, final api.DecisionRoute, revision string) bool {
	if c.PolicyRevision == "" || !validOrigin(c.ScenarioOrigin, scenario, c.ScenarioPolicyRevision, revision) {
		return false
	}
	switch c.Phase {
	case "complete":
		return validOrigin(c.FinalOrigin, final, c.PolicyRevision, revision)
	case "presented":
		return c.PolicyRevision == revision
	default:
		return true
	}
}
