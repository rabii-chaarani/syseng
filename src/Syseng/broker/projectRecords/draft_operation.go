package projectRecords

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Edit binds the owner observation before admission. A lost transaction
// outcome can only be resolved by Reconcile, never by repeating Commit.
func (w DraftWriter) Edit(o DraftObservation) func(context.Context, api.AgentAttempt, func() firstCheck) (*bc.UC01WorkingDraftSource, error) {
	edit := w.EditWithDisposition(o)
	return func(ctx context.Context, a api.AgentAttempt, check func() firstCheck) (*bc.UC01WorkingDraftSource, error) {
		source, disposition, err := edit(ctx, a, check)
		if err != nil && disposition == bc.UC01DraftWriteDispositionCommitted {
			return nil, errors.Join(designwork.ErrDraftCommittedUnread, err)
		}
		return source, err
	}
}

func (w DraftWriter) EditWithDisposition(o DraftObservation) func(context.Context, api.AgentAttempt, func() firstCheck) (*bc.UC01WorkingDraftSource, bc.UC01DraftWriteDisposition, error) {
	raw, err := encode(o)
	return func(ctx context.Context, a api.AgentAttempt, check func() firstCheck) (*bc.UC01WorkingDraftSource, bc.UC01DraftWriteDisposition, error) {
		if err != nil || check == nil {
			return nil, bc.UC01DraftWriteDispositionNoAttempt, errDraftDenied
		}
		frozen, err := decode[DraftObservation](raw)
		if err != nil {
			return nil, bc.UC01DraftWriteDispositionNoAttempt, err
		}
		p, err := w.Prepare(ctx, a, frozen, check())
		if err != nil {
			return nil, bc.UC01DraftWriteDispositionNoAttempt, err
		}
		disposition, err := w.commitWithDisposition(ctx, a, p, check())
		if err != nil {
			return nil, disposition, err
		}
		if disposition != bc.UC01DraftWriteDispositionCommitted {
			return nil, disposition, errDraftDenied
		}
		source, err := w.Reconcile(ctx, a, frozen.Draft.DraftId, check())
		return source, disposition, err
	}
}
