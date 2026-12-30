package projectRecords

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type scenarioRetirementChange struct {
	scope   bc.UC01ScenarioReviewScope
	checked bc.UC01CheckedScenarioOffer
	notice  bc.UC01ScenarioAgreementRetirement
}

func scenarioRetirementChanges(updates *bc.UC01ScenarioAgreementUpdates) ([]scenarioRetirementChange, error) {
	if updates == nil || len(updates.Changes) == 0 || len(updates.Changes) != len(updates.CheckedOffers) || len(updates.Changes) != len(updates.RetirementWitnesses) {
		return nil, errDraftDenied
	}
	changes := make([]scenarioRetirementChange, 0, len(updates.Changes))
	seen := make(map[string]struct{}, len(updates.Changes))
	for i, change := range updates.Changes {
		if change.Expected == nil || change.IssueOffer != nil || change.AcceptAgreement != nil || change.RetireAgreement == nil ||
			change.RetireAgreement.Cause != bc.UC01ScenarioRetirementCauseReopened && change.RetireAgreement.Cause != bc.UC01ScenarioRetirementCauseSuperseded ||
			!sameScenarioValue(change.Expected, &change.RetireAgreement.Previous) || !sameScenarioValue(change.RetireAgreement, &updates.RetirementWitnesses[i]) ||
			!sameScenarioValue(change.Expected, &updates.CheckedOffers[i].Scope) || updates.CheckedOffers[i].ValidationSequence <= 0 ||
			updates.CheckedOffers[i].Verified.Revision != change.Expected.Offer.Draft.Revision ||
			updates.CheckedOffers[i].Proposal.Reviewer != change.Expected.Reviewer ||
			!sameScenarioValue(updates.CheckedOffers[i].Proposal.Terms, updates.CheckedOffers[i].Verified.Terms) {
			return nil, errDraftDenied
		}
		stage := change.Expected.Offer.Draft.Revision.StageName
		if _, exists := seen[stage]; exists {
			return nil, errDraftDenied
		}
		seen[stage] = struct{}{}
		changes = append(changes, scenarioRetirementChange{*change.Expected, updates.CheckedOffers[i], *change.RetireAgreement})
	}
	return changes, nil
}

func applyScenarioRetirementUpdates(ctx context.Context, write designRowWriter, project string, updates *bc.UC01ScenarioAgreementUpdates) error {
	changes, err := scenarioRetirementChanges(updates)
	if err != nil {
		return err
	}
	records := make([]bc.UC01ScenarioAgreementRecord, len(changes))
	writeRows := make([]designRow, 0, len(changes))
	for i, change := range changes {
		if change.scope.Reviewer.Role != api.CallerRoleEngineer || change.scope.Reviewer.ProjectId != project {
			return errDraftDenied
		}
		record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, project, "", "", scenarioReviewKind, change.scope.Offer.Draft.Revision.StageName)
		if err != nil || record == nil || !sameScenarioValue(&record.Review, &change.scope) || !sameScenarioValue(record.CheckedOffer, &change.checked) ||
			!validRetirementRecord(*record, change.notice) {
			return errDraftDenied
		}
		records[i] = *record
		if records[i].RetiredBy == nil {
			records[i].RetiredBy = &change.notice
		}
		if records[i].Accepted != nil {
			records[i].Accepted = nil
		}
		if !sameScenarioValue(record, &records[i]) {
			writeRows = append(writeRows, designRow{scenarioReviewKind, change.scope.Offer.Draft.Revision.StageName, records[i]})
		}
	}
	return writeDesignRows(ctx, write, project, writeRows)
}

func validRetirementRecord(record bc.UC01ScenarioAgreementRecord, notice bc.UC01ScenarioAgreementRetirement) bool {
	if record.RetiredBy != nil && !sameScenarioValue(record.RetiredBy, &notice) {
		return false
	}
	a := record.Accepted
	return a == nil || record.CheckedOffer != nil && sameScenarioValue(a.ReviewedOffer, record.Review.Offer) &&
		sameScenarioValue(a.ReviewedScenario, record.CheckedOffer.Proposal) && sameScenarioValue(a.Verified, record.CheckedOffer.Verified)
}
