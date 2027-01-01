package designcontrol

import (
	"encoding/json"
	"reflect"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Read the protected verdict without presenting an offer or starting a run.
func (w WorkspaceReader) finalStatus(result *api.WorkspaceStatus, snapshot st.DesignSnapshot, who api.AuthenticatedCaller) {
	c, settings := snapshot.Current, snapshot.Settings
	workspace := snapshot.History[0].PolicyRevision != ""
	if !workspace && c.Key == "" {
		return
	}
	result.Revision.StageName = "Final validation"
	result.StageName = &result.Revision.StageName
	result.Outcome = api.UC01OutcomeQuestion
	f := StandaloneFinal{History: snapshot.History, Reviewer: who, Current: c, Settings: settings}
	if json.Unmarshal(w.Qualification, &f.Qualification) != nil || f.Qualification.Design != w.DesignID || !f.projectFinal(result, workspace) {
		result.Outcome = api.UC01OutcomeBlocked
		result.Findings = append(result.Findings, "Final checks are unavailable or differ from the enrolled design. Refresh the qualification and validation evidence.")
	}
}

func (f *StandaloneFinal) projectFinal(result *api.WorkspaceStatus, workspace bool) bool {
	q, c := f.Qualification, f.Current
	if _, _, _, err := f.assembly(); err != nil {
		return false
	}
	if c.Key == "" {
		result.Findings = append(result.Findings, "No current scenario agreement is recorded.")
		return true
	}
	if c.Reviewer != f.Reviewer || c.Assembly != q.Fingerprint || c.Qualification != designDigest(q) || workspace != (c.PolicyRevision != "") {
		return false
	}
	if workspace && (!reflect.DeepEqual(c.Terms, q.Scenarios) || !f.acceptsOrigin("Scenario agreement", c.ScenarioOrigin, c.ScenarioPolicyRevision)) {
		return false
	}
	return f.projectDisposition(result, workspace)
}

// Legacy histories have no policy-bound decisions to display.
func (f *StandaloneFinal) recordDisposition(result *api.WorkspaceStatus, point string, outcome api.UC01Outcome) {
	c := f.Current
	if c.PolicyRevision == "" {
		return
	}
	policy, origin := c.PolicyRevision, c.FinalOrigin
	if point == "Scenario agreement" {
		policy, origin = c.ScenarioPolicyRevision, c.ScenarioOrigin
	}
	binding := *result.Revision
	binding.StageName = point
	result.History = append(result.History, api.StageDecision{Revision: binding, PolicyRevision: policy, Origin: origin, Outcome: outcome})
}

func (f *StandaloneFinal) projectDisposition(result *api.WorkspaceStatus, workspace bool) bool {
	c := f.Current
	if c.Phase == "declined" {
		if workspace && c.ScenarioOrigin != api.DecisionRouteHumanReview {
			return false
		}
		f.recordDisposition(result, "Scenario agreement", api.UC01OutcomeRejected)
		result.Outcome = api.UC01OutcomeRejected
		result.Findings = append(result.Findings, "The engineer declined the scenario terms.")
		return true
	}
	switch c.Phase {
	case "agreed", "running", "presented", "withheld", "complete":
		f.recordDisposition(result, "Scenario agreement", api.UC01OutcomeAccepted)
	default:
		return false
	}
	return f.projectVerdict(result, workspace)
}

func (f *StandaloneFinal) projectVerdict(result *api.WorkspaceStatus, workspace bool) bool {
	c, q := f.Current, f.Qualification
	switch c.Phase {
	case "agreed":
		result.Findings = append(result.Findings, "Scenario agreement recorded. Final checks are pending.")
	case "running":
		result.Findings = append(result.Findings, "Final validation is in progress or needs reconciliation.")
	case "presented", "withheld":
		if !f.reviewEvidence(workspace) {
			return false
		}
		if c.Phase == "presented" {
			result.Findings = append(result.Findings, "Final validation is awaiting a decision.")
			return true
		}
		result.Findings = append(result.Findings, "The engineer withheld final acceptance.")
		result.Outcome = api.UC01OutcomeRejected
		f.recordDisposition(result, "Final validation", result.Outcome)
	case "complete":
		if !f.currentObservations() || !completedStandalone(c, q.Design, q.Revision) ||
			workspace && !f.acceptsOrigin("Final validation", c.FinalOrigin, c.PolicyRevision) ||
			c.FinalOrigin == api.DecisionRouteAutomatic && !assessed(q) {
			return false
		}
		result.Outcome = api.UC01OutcomeComplete
		f.recordDisposition(result, "Final validation", result.Outcome)
	}
	return true
}
