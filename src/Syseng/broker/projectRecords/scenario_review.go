package projectRecords

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const scenarioReviewKind = "uc01-scenario-review"

type scenarioReviewState struct {
	Reviewer        api.AuthenticatedCaller
	Presented       *api.UC01ApprovalOffer
	Scenario        *bc.UC01ScenarioAgreementRecord
	Reopened        *api.UC01RevisionBinding
	ScenarioUpdates *bc.UC01ScenarioAgreementUpdates `json:"scenarioUpdates,omitempty"`
	Consumed        bool
}

// Called in the protected review transaction, alongside the ordinary vote.
func settleScenarioReview(ctx context.Context, write designRowWriter, p string, reg bc.UC01DraftValidationRegistration, ledger *bc.UC01ReviewLedger, previous, next []byte) error {
	var before, after scenarioReviewState
	if json.Unmarshal(next, &after) != nil || previous != nil && json.Unmarshal(previous, &before) != nil {
		return errDraftDenied
	}
	if after.ScenarioUpdates != nil {
		changes, err := scenarioRetirementChanges(after.ScenarioUpdates)
		if err != nil || after.Reopened == nil || before.Reopened != nil && *before.Reopened != *after.Reopened {
			return errDraftDenied
		}
		for _, change := range changes {
			if change.notice.Cause != bc.UC01ScenarioRetirementCauseReopened || change.scope.Reviewer != after.Reviewer ||
				*after.Reopened != change.scope.Offer.Draft.Revision ||
				!slices.ContainsFunc(ledger.Approved, func(a bc.UC01ApprovedDraft) bool { return sameScenarioValue(&a.ReviewedOffer, &change.scope.Offer) }) {
				return errDraftDenied
			}
		}
		return applyScenarioRetirementUpdates(ctx, write, p, after.ScenarioUpdates)
	}
	if after.Reopened != nil && before.Reopened == nil {
		record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, p, "", "", scenarioReviewKind, after.Reopened.StageName)
		if err != nil || record != nil && record.Review.Offer.Draft.Revision == *after.Reopened {
			return errDraftDenied
		}
	}
	if after.Scenario == nil {
		return nil
	}
	record := after.Scenario
	scope := record.Review
	stage := reg.Source.Revision.StageName
	if !validScenario(record, reg.Source) || after.Reviewer != scope.Reviewer || after.Presented == nil || !sameScenarioValue(scope.Offer, *after.Presented) || scope.Offer.OfferId != reg.Validation.AttemptId || record.CheckedOffer.ValidationSequence != reg.Validation.Sequence || !slices.ContainsFunc(ledger.Working, func(d api.UC01Draft) bool { return sameScenarioValue(d, scope.Offer.Draft) }) {
		return errDraftDenied
	}
	current, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, p, "", "", scenarioReviewKind, stage)
	if err != nil {
		return err
	}
	if before.Scenario == nil {
		if record.Accepted != nil || after.Consumed {
			return errDraftDenied
		}
		if current != nil && (current.RetiredBy == nil || current.CheckedOffer == nil || current.CheckedOffer.ValidationSequence >= reg.Validation.Sequence || current.Review.Offer.OfferId == scope.Offer.OfferId) {
			return errDraftDenied
		}
	} else if !sameScenarioValue(current, before.Scenario) || !sameScenarioValue(current.CheckedOffer, record.CheckedOffer) || current.Accepted != nil || record.Accepted != nil && !after.Consumed {
		return errDraftDenied
	}
	return writeDesignRows(ctx, write, p, []designRow{{scenarioReviewKind, stage, record}})
}

func validScenario(r *bc.UC01ScenarioAgreementRecord, source bc.UC01WorkingDraftSource) bool {
	if r == nil || r.CheckedOffer == nil || r.RetiredBy != nil {
		return false
	}
	w := r.CheckedOffer
	t := w.Verified.Terms
	scope := r.Review
	if !sameScenarioValue(w.Scope, scope) || w.Proposal.Reviewer != scope.Reviewer || scope.Reviewer.Role != api.CallerRoleEngineer || scope.Reviewer.ProjectId != source.Base.Scope.ProjectId || w.Proposal.Terms != t || t.Base != source.Base || w.Verified.Revision != source.Revision || scope.Offer.Draft.Revision != source.Revision || !slices.Equal(source.ObservedInputs, w.Verified.CheckedInputs) || !slices.Equal(w.Verified.CheckedInputs, scope.Offer.Draft.Inputs) {
		return false
	}
	a := r.Accepted
	return a == nil || sameScenarioValue(a.ReviewedOffer, scope.Offer) && a.ReviewedScenario == w.Proposal && sameScenarioValue(a.Verified, w.Verified)
}

// SQLite gob records and the protected JSON transaction encode empty modeled
// lists differently. Compare the complete generated wire representation.
func sameScenarioValue[T any](a, b T) bool {
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	return err == nil && bytes.Equal(left, right)
}

func readScenarioAgreements(ctx context.Context, query rowQuerier, project string, stages []string) ([]bc.UC01ScenarioAgreementRecord, error) {
	seen := make(map[string]struct{}, len(stages))
	var records []bc.UC01ScenarioAgreementRecord
	for _, stage := range stages {
		if stage == "" {
			return nil, errDraftDenied
		}
		if _, ok := seen[stage]; ok {
			continue
		}
		seen[stage] = struct{}{}
		record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, query, project, "", "", scenarioReviewKind, stage)
		if err != nil {
			return nil, err
		}
		if record != nil {
			if record.Review.Offer.Draft.Revision.StageName != stage {
				return nil, errDraftDenied
			}
			records = append(records, *record)
		}
	}
	return records, nil
}

func retireSupersededScenarios(ctx context.Context, write designRowWriter, project string, previous *api.UC01RevisionBinding, reassessment *designwork.Reassessment, before, after bc.UC01ReviewLedger, order []string) error {
	var affected []string
	var updates *bc.UC01ScenarioAgreementUpdates
	if reassessment != nil {
		if !sameScenarioValue(reassessment.Before, before) || !sameScenarioValue(reassessment.After, after) || len(after.CommittedKeys) <= len(before.CommittedKeys) {
			return errDraftDenied
		}
		affected, updates = reassessment.AffectedStages, reassessment.ScenarioUpdates
	}
	candidates := make(map[string]struct{}, len(affected)+1)
	if previous != nil {
		candidates[previous.StageName] = struct{}{}
	}
	last := -1
	for _, stage := range affected {
		index := slices.Index(order, stage)
		if index <= last || !slices.Contains(after.Revalidate, stage) || !slices.ContainsFunc(before.Working, func(d api.UC01Draft) bool { return d.Revision.StageName == stage }) {
			return errDraftDenied
		}
		last = index
		candidates[stage] = struct{}{}
	}
	for _, stage := range after.Revalidate {
		if !slices.Contains(before.Revalidate, stage) && !slices.Contains(affected, stage) {
			return errDraftDenied
		}
	}
	for _, draft := range before.Working {
		if !slices.ContainsFunc(after.Working, func(next api.UC01Draft) bool {
			return next.Revision.StageName == draft.Revision.StageName && next.Revision == draft.Revision
		}) {
			candidates[draft.Revision.StageName] = struct{}{}
		}
	}
	if updates == nil {
		for stage := range candidates {
			record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, project, "", "", scenarioReviewKind, stage)
			if err != nil || record != nil && record.RetiredBy == nil {
				return errDraftDenied
			}
		}
		return nil
	}
	changes, err := scenarioRetirementChanges(updates)
	if err != nil {
		return err
	}
	byStage := make(map[string]scenarioRetirementChange, len(changes))
	for _, change := range changes {
		stage := change.scope.Offer.Draft.Revision.StageName
		if change.notice.Cause != bc.UC01ScenarioRetirementCauseSuperseded {
			return errDraftDenied
		}
		if _, ok := candidates[stage]; !ok {
			return errDraftDenied
		}
		previous := false
		for _, draft := range before.Working {
			if draft.Revision.StageName == stage && draft.DraftId == change.scope.Offer.Draft.DraftId && draft.Revision == change.scope.Offer.Draft.Revision {
				previous = true
				break
			}
		}
		if !previous {
			return errDraftDenied
		}
		byStage[stage] = change
	}
	for stage := range candidates {
		record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, project, "", "", scenarioReviewKind, stage)
		if err != nil {
			return err
		}
		change, supplied := byStage[stage]
		if record != nil && record.RetiredBy == nil && (!supplied || !sameScenarioValue(&record.Review, &change.scope) || !sameScenarioValue(record.CheckedOffer, &change.checked)) {
			return errDraftDenied
		}
		if supplied && record == nil {
			return errDraftDenied
		}
	}
	return applyScenarioRetirementUpdates(ctx, write, project, updates)
}
