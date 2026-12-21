package projectRecords

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Edit binds the owner observation before admission. A lost transaction
// outcome can only be resolved by Reconcile, never by repeating Commit.
func (w DraftWriter) Edit(o DraftObservation) func(context.Context, api.AgentAttempt, func() firstCheck) (*bc.UC01WorkingDraftSource, error) {
	raw, err := encode(o)
	return func(ctx context.Context, a api.AgentAttempt, check func() firstCheck) (*bc.UC01WorkingDraftSource, error) {
		if err != nil || check == nil {
			return nil, errDraftDenied
		}
		frozen, err := decode[DraftObservation](raw)
		if err != nil {
			return nil, err
		}
		p, err := w.Prepare(ctx, a, frozen, check())
		if err != nil {
			return nil, err
		}
		if err = w.Commit(ctx, a, p, check()); err != nil {
			return nil, err
		}
		return w.Reconcile(ctx, a, frozen.Draft.DraftId, check())
	}
}
