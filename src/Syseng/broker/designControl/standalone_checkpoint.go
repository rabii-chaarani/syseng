package designcontrol

import (
	"encoding/json"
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
		s.StageName = "Final validation"
		s.NextStage = ""
	default:
		return errStandalone
	}
	return nil
}

func completedStandalone(c st.Checkpoint, design, revision string) bool {
	var saved finalPresentation
	if json.Unmarshal(c.Presentation, &saved) != nil || saved.Decision == nil ||
		!validFinalDecision(*saved.Decision) || saved.Decision.FinalConfirmation == nil ||
		saved.Reviewer != c.Reviewer || saved.Withheld || saved.Receipt.Outcome != api.UC01OutcomeComplete {
		return false
	}
	offer := saved.Offer
	return saved.Version == revision && offer.Assembly.CandidateId == design &&
		offer.Assembly.Revision.RevisionKey == revision && offer.Assembly.Revision.Fingerprint == c.Assembly &&
		offer.Assembly.Revision.StageName == "Final validation" && offer.ApprovalOffer.Draft.Revision == offer.Assembly.Revision &&
		offer.ApprovalOffer.OfferId == c.Attempt && saved.Decision.OfferId == c.Attempt &&
		saved.Decision.DraftId == design && offer.ApprovalOffer.Draft.DraftId == design
}
