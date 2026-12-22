package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const scenarioReviewKind = "uc01-scenario-review"

type scenarioReviewState struct {
	Reviewer  api.AuthenticatedCaller
	Presented *api.UC01ApprovalOffer
	Scenario  *bc.UC01ScenarioAgreementRecord
	Reopened  *api.UC01RevisionBinding
	Consumed  bool
}

// Called in the protected review transaction, alongside the ordinary vote.
func settleScenarioReview(ctx context.Context, tx *sql.Tx, p string, reg bc.UC01DraftValidationRegistration, ledger *bc.UC01ReviewLedger, previous, next []byte) error {
	var before, after scenarioReviewState
	if json.Unmarshal(next, &after) != nil || previous != nil && json.Unmarshal(previous, &before) != nil {
		return errDraftDenied
	}
	if after.Reopened != nil && before.Reopened == nil {
		return retireScenario(ctx, tx, p, *after.Reopened, bc.UC01ScenarioRetirementCauseReopened)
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
	current, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, tx, p, "", "", scenarioReviewKind, stage)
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
	return writeDesignRows(ctx, tx, p, []designRow{{scenarioReviewKind, stage, record}})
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

func retireScenario(ctx context.Context, write designRowWriter, p string, rev api.UC01RevisionBinding, cause bc.UC01ScenarioRetirementCause) error {
	record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, write, p, "", "", scenarioReviewKind, rev.StageName)
	if err != nil || record == nil {
		return err
	}
	if record.Review.Offer.Draft.Revision != rev || record.RetiredBy != nil {
		return nil
	}
	record.RetiredBy = &bc.UC01ScenarioAgreementRetirement{Previous: record.Review, Cause: cause}
	return writeDesignRows(ctx, write, p, []designRow{{scenarioReviewKind, rev.StageName, record}})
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

// Supersession invalidates both the changed working revision and dependent
// stages marked for revalidation in this same owner transaction.
func retireSupersededScenarios(ctx context.Context, write designRowWriter, project string, previous *api.UC01RevisionBinding, ledger *bc.UC01ReviewLedger) error {
	if previous == nil {
		return nil
	}
	if err := retireScenario(ctx, write, project, *previous, bc.UC01ScenarioRetirementCauseSuperseded); err != nil {
		return err
	}
	for _, draft := range ledger.Working {
		if slices.Contains(ledger.Revalidate, draft.Revision.StageName) {
			if err := retireScenario(ctx, write, project, draft.Revision, bc.UC01ScenarioRetirementCauseSuperseded); err != nil {
				return err
			}
		}
	}
	return nil
}
