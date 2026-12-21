package gateway

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type editKey struct {
	caller            contracts.AuthenticatedCaller
	operation, editID string
}

// A gateway remembers unresolved edits for its lifetime. The workflow owner
// retains durable evidence and must check it in Permit after a restart.
func (a *sourcePublicationAuthority) applyEdit(ctx context.Context, e ProtectedEffect) (string, error) {
	key := editKey{a.attempt.Caller, a.attempt.Operation, e.EditID}
	pending := &a.gateway.pendingEdits
	// Reserve before entry. Concurrent attempts cannot reconcile an in-flight edit.
	var busy *contracts.AgentAttempt
	prior, loaded := pending.LoadOrStore(key, busy)
	if loaded {
		old := prior.(*contracts.AgentAttempt)
		if old == nil || old.AttemptId == a.attempt.AttemptId || e.Reconcile == nil || !pending.CompareAndSwap(key, old, busy) {
			return "independent denial", nil
		}
		safe, err := e.Reconcile(ctx, copiedAttempt(*old), key.editID)
		if err != nil || !safe {
			pending.Store(key, old)
			return "independent denial", err
		}
	}
	outcome, err := a.apply(ctx, e)
	if err != nil {
		pending.Store(key, &a.attempt)
	} else {
		pending.Delete(key)
	}
	return outcome, err
}
