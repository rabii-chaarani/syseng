package designcontrol

import (
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Project only the disposition. The agent never receives a review capability.
func ApplyStandaloneCheckpoint(r *api.DesignReply, c st.Checkpoint, project string) error {
	s := r.Standalone
	if s == nil || s.NextStage != "Final validation" || s.Status != "approved" || s.Fingerprint != c.Assembly || c.Reviewer.ProjectId != project || c.Reviewer.Role != api.CallerRoleEngineer || !identified(c.Key, c.Qualification, c.Reviewer.PrincipalId) {
		return errStandalone
	}
	switch c.Phase {
	case "declined":
		r.Reason = "Protected scenario agreement is outstanding."
	case "agreed":
		r.Reason = "Scenario agreement recorded. Final validation is ready."
	case "running":
		r.Reason = "Final validation is in progress or needs reconciliation."
	case "presented":
		r.Reason = "Final validation is awaiting the engineer's decision."
	case "withheld":
		r.Reason = "The engineer withheld final acceptance."
	case "complete":
		if !completedStandalone(c, s.DesignId, s.Revision) {
			return errStandalone
		}
		r.Outcome = api.UC01OutcomeComplete
		r.Reason = "Final review completed."
		if c.FinalOrigin == api.DecisionRouteAutomatic {
			r.Reason = "Final validation passed automatically."
		}
		s.StageName = "Final validation"
		s.NextStage = ""
	default:
		return errStandalone
	}
	return nil
}

func completedStandalone(c st.Checkpoint, design, revision string) bool {
	var saved finalPresentation
	if json.Unmarshal(c.Presentation, &saved) != nil || saved.Reviewer != c.Reviewer || saved.Withheld || !identified(c.Attempt) {
		return false
	}
	if c.PolicyRevision != "" {
		if !identified(c.ScenarioPolicyRevision, c.AgreementKey) || (c.ScenarioOrigin != api.DecisionRouteHumanReview && c.ScenarioOrigin != api.DecisionRouteAutomatic) ||
			(c.FinalOrigin != api.DecisionRouteHumanReview && c.FinalOrigin != api.DecisionRouteAutomatic) || !c.Matches(c.Terms) {
			return false
		}
	} else if c.ScenarioOrigin != "" || c.FinalOrigin != "" {
		return false
	}
	if c.FinalOrigin == api.DecisionRouteAutomatic {
		if saved.Decision != nil || saved.Receipt.Outcome != "" {
			return false
		}
	} else if saved.Decision == nil || !validFinalDecision(*saved.Decision) || saved.Decision.FinalConfirmation == nil ||
		saved.Decision.OfferId != c.Attempt || saved.Decision.DraftId != design || saved.Receipt.Outcome != api.UC01OutcomeComplete {
		return false
	}
	return currentStandaloneEvidence(c, saved, design, revision)
}

func currentStandaloneEvidence(c st.Checkpoint, saved finalPresentation, design, revision string) bool {
	offer := saved.Offer
	if offer.ModelChecks.Outcome != api.UC01OutcomeAccepted || len(offer.ModelChecks.Findings) > 0 || len(c.Outcomes) == 0 || len(offer.Simulations.Results) != len(c.Outcomes) || !offer.TraceEvidence.NeedsTraceable || !offer.TraceEvidence.VerificationExpected ||
		offer.TraceEvidence.Checked != offer.Assembly.Revision || offer.TraceEvidence.AttemptId != c.Attempt {
		return false
	}
	for i, result := range offer.Simulations.Results {
		s := result.Scenario
		if result.Outcome != api.UC01OutcomeAccepted || !s.ExpectedBehaviourObserved || s.ObservedRevision != offer.Assembly.Revision || s.Disposition != bc.UC01ExecutionStateCompleted || len(c.Outcomes[i]) == 0 {
			return false
		}
		if c.PolicyRevision != "" && s.ScenarioId != c.Terms[i].Name+"/"+c.Terms[i].Schedule {
			return false
		}
	}
	return saved.Version == revision && offer.Assembly.CandidateId == design &&
		offer.Assembly.Revision.RevisionKey == revision && offer.Assembly.Revision.Fingerprint == c.Assembly &&
		offer.Assembly.Revision.StageName == "Final validation" && offer.ApprovalOffer.Draft.Revision == offer.Assembly.Revision &&
		offer.ApprovalOffer.OfferId == c.Attempt && offer.ApprovalOffer.Draft.DraftId == design
}

func (f *StandaloneFinal) reviewEvidence(workspace bool) bool {
	c, q := f.Current, f.Qualification
	var saved finalPresentation
	if !identified(c.Attempt) || !f.currentObservations() || json.Unmarshal(c.Presentation, &saved) != nil ||
		saved.Reviewer != f.Reviewer || !currentStandaloneEvidence(c, saved, q.Design, q.Revision) {
		return false
	}
	if c.Phase == "presented" {
		return saved.Decision == nil && !saved.Withheld && c.FinalOrigin == "" && (!workspace || c.PolicyRevision == f.Settings.PolicyRevision)
	}
	return saved.Withheld && saved.Decision != nil && validFinalDecision(*saved.Decision) && saved.Decision.FinalConfirmation == nil &&
		saved.Decision.OfferId == c.Attempt && saved.Decision.DraftId == q.Design &&
		(!workspace || c.FinalOrigin == api.DecisionRouteHumanReview && f.acceptsOrigin("Final validation", c.FinalOrigin, c.PolicyRevision))
}
