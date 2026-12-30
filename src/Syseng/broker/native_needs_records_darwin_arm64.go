package broker

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type needsWriter struct {
	pr.DraftWriter
	session  *nativeNeeds
	observed *pr.RegisteredNeedsPolicy
}

func (w needsWriter) DraftHead(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftPreparationRead, check first.Check) (designwork.Head, error) {
	h, err := w.DraftWriter.DraftHead(ctx, a, q, check)
	if err != nil || h.Previous != nil || h.Correction != nil || h.Read.FirstNeedsLineage == nil || h.Read.Base != w.session.installation.spec.State.Base || len(h.Read.ApprovedInputs)+len(h.Sources) != 0 {
		return designwork.Head{}, errNeedsUnavailable
	}
	return h, nil
}

func (w needsWriter) CommitObserved(ctx context.Context, a api.AgentAttempt, o pr.DraftObservation, b bc.UC01DraftEffectBinding, u bc.ProjectRecordUpdate, check func() first.Check) (bc.UC01DraftEffectReceipt, error) {
	if !w.session.live(ctx) {
		return bc.UC01DraftEffectReceipt{Write: bc.UC01DraftWriteDispositionNoAttempt, ProposedEffect: b, RecordWrite: u.DraftWrite}, errNeedsUnavailable
	}
	return w.DraftWriter.CommitObserved(ctx, a, o, b, u, check)
}

func (w *needsWriter) ReadRegistration(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftRegistrationRead, check first.Check) (*bc.UC01DraftRegistrationObservation, error) {
	r, err := w.DraftWriter.ReadRegistration(ctx, a, q, check)
	if err == nil && r != nil {
		n := w.session
		w.observed = &pr.RegisteredNeedsPolicy{Writer: w.DraftWriter, Attempt: a, Read: *r, Reviewer: n.reviewer, Revision: n.installation.spec.State.PolicyRevision}
	}
	return r, err
}
