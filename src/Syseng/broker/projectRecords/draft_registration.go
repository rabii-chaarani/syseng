package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const registrationRecord = "uc01-validation-registration"

type registeredDraft struct {
	Attempt api.AgentAttempt
	Receipt bc.UC01DraftValidationRegistrationReceipt
}

func (w DraftWriter) Register(ctx context.Context, a api.AgentAttempt, r bc.UC01DraftValidationRegistration, check firstCheck) error {
	return w.fence(ctx, a, check, func(tx *sql.Tx) error {
		project := a.Caller.ProjectId
		if !validDraftIdentity(r.Exchange.InvocationId) || !validDraftIdentity(r.Exchange.RequestId) || !validDraftIdentity(r.EffectId) || !validDraftIdentity(r.Validation.AttemptId) || r.Validation.Sequence < 1 {
			return errDraftDenied
		}
		for _, id := range []string{a.AttemptId, r.Validation.AttemptId, r.EffectId} {
			reserved, err := readRecord[finalReviewAttemptBinding](ctx, tx, project, "", "", finalReviewAttemptRecord, id)
			if err != nil || reserved != nil {
				return errDraftDenied
			}
		}
		prior, err := readRecord[registeredDraft](ctx, tx, project, "", "", registrationRecord, r.EffectId)
		if err != nil || prior != nil {
			return errDraftDenied
		}
		pending, err := readRecord[draftSettlement](ctx, tx, project, "", "", pendingDraft, "current")
		if err != nil || pending != nil || !currentDraftSource(ctx, tx, project, r.Source) {
			return errDraftDenied
		}
		version := r.ExpectedDesignVersion
		schedule, err := readRecord[firstSchedule](ctx, tx, project, "", "", "uc01-draft-stage-schedule", "current")
		if err != nil || schedule == nil || version == "" || schedule.Version != version || !firstSame(ctx, tx, project, "design-version", version) {
			return errDraftDenied
		}
		// Re-registering unchanged source must not discard a pending
		// clarification or sidestep an outstanding correction.
		if change, err := currentCorrection(ctx, tx, project, version); err != nil || change != nil {
			return errDraftDenied
		}
		ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, project, "", "", designRecord, "current")
		if err != nil || ledger == nil || !registerAttempt(ledger, r) {
			return errDraftDenied
		}
		version = rand.Text()
		schedule.Version = version
		receipt := bc.UC01DraftValidationRegistrationReceipt{Registration: r, Disposition: bc.UC01DraftRegistrationDispositionRegistered, RegisteredDesignVersion: &version, RegisteredLedger: ledger}
		return writeDesignRows(ctx, tx, project, []designRow{
			{designRecord, "current", ledger}, {"design-version", "current", version}, {"uc01-draft-stage-schedule", "current", schedule},
			{registrationRecord, r.EffectId, registeredDraft{a, receipt}},
		})
	})
}

func currentDraftSource(ctx context.Context, tx *sql.Tx, project string, src bc.UC01WorkingDraftSource) bool {
	got, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, project, "", "", draftSource, src.Revision.StageName)
	return err == nil && got != nil && reflect.DeepEqual(*got, src)
}

func registerAttempt(l *bc.UC01ReviewLedger, r bc.UC01DraftValidationRegistration) bool {
	id := r.Validation
	if id.Sequence <= l.LastValidationSequence || slices.Contains(l.AttemptIds, id.AttemptId) {
		return false
	}
	if !slices.ContainsFunc(l.Working, func(d api.UC01Draft) bool {
		return d.Revision == r.Source.Revision && d.InputsObserved && slices.Equal(d.Inputs, r.Source.ObservedInputs)
	}) {
		return false
	}
	for _, input := range r.Source.ObservedInputs {
		if !slices.ContainsFunc(l.Approved, func(d bc.UC01ApprovedDraft) bool { return d.ReviewedOffer.Draft.Revision == input }) {
			return false
		}
	}
	l.AttemptIds = append(l.AttemptIds, id.AttemptId)
	l.LastValidationSequence = id.Sequence
	return true
}

func (w DraftWriter) ReadRegistration(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftRegistrationRead, check firstCheck) (*bc.UC01DraftRegistrationObservation, error) {
	r := q.Registration
	if q.Exchange.InvocationId != r.Exchange.InvocationId || q.Exchange.RequestId == "" || q.Exchange == r.Exchange {
		return nil, errDraftDenied
	}
	out := bc.UC01DraftRegistrationObservation{Request: q}
	err := w.fence(ctx, a, check, func(tx *sql.Tx) error {
		return readRegistration(ctx, tx, a, &out)

	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func readRegistration(ctx context.Context, tx *sql.Tx, a api.AgentAttempt, out *bc.UC01DraftRegistrationObservation) error {
	r := out.Request.Registration
	project := a.Caller.ProjectId
	row, err := readRecord[registeredDraft](ctx, tx, project, "", "", registrationRecord, r.EffectId)
	if err != nil || row == nil || !reflect.DeepEqual(row.Attempt, a) || !reflect.DeepEqual(row.Receipt.Registration, r) {
		return errDraftDenied
	}
	out.Receipt = &row.Receipt
	v, err := readRecord[string](ctx, tx, project, "", "", "design-version", "current")
	if err != nil || v == nil || row.Receipt.RegisteredDesignVersion == nil || row.Receipt.RegisteredLedger == nil {
		return errDraftDenied
	}
	if *v == *row.Receipt.RegisteredDesignVersion && (!currentDraftSource(ctx, tx, project, r.Source) || !firstSame(ctx, tx, project, designRecord, *row.Receipt.RegisteredLedger)) {
		return errDraftDenied
	}
	out.CurrentDesignVersion = v
	return nil
}
