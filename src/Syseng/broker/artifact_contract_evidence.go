package broker

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

// Exactly one model read, on this invocation's private connection. Never
// substitute a general source receipt when declaration evidence is absent.
func inspectContracts(ctx context.Context, p bc.WorkflowDispatchPortPeer, adapter modeladapter.Adapter, bound bc.BoundModelSelection, exchange bc.EvidenceExchange, attest func(*bc.ModelEvidenceResult)) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q := <-p.ModelRequest:
		if q == nil || q.Operation != bc.ModelEvidenceOperationInspectSourceGeneration || q.Exchange == nil || *q.Exchange != exchange || (bc.BoundModelSelection{Scope: q.Scope, ModelEntry: q.ModelEntry}) != bound {
			return errors.New("unexpected contract model request")
		}
		result := adapter.InspectContracts(ctx, *q)
		attest(&result)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case p.ModelEvidence <- &result:
			return nil
		}
	}
}
