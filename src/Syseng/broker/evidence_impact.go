package broker

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func frozenImpactRequest(r api.AssessChangeImpactWithEvidenceCall) api.AgentCall {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil
	}
	frozen, err := observationwire.DecodeCatalogCall(observationwire.ImpactEvidenceOperation, raw)
	if err != nil {
		return nil
	}
	return frozen
}

func (p EvidenceProviders) resolveImpact(ctx context.Context, port bc.RepositoryEvidencePortPeer, d *bc.WorkflowDispatch, r api.AssessChangeImpactWithEvidenceCall) error {
	if !bc.ImpactEvidenceEnabled() {
		return errors.New("change evidence disabled")
	}
	head, err := resolveImpactSelection(ctx, port, *d, r.Repository)
	if err != nil {
		return err
	}
	// Scope is the single immutable head enrolled on this endpoint.
	if head != nil && *head != p.Scope {
		head = nil
	}
	d.RepositoryEvidenceScope = head
	if head != nil && r.Kind == api.ImpactChangeKindCompleted && r.CompletedBase != nil {
		d.CompletedBaseScope, err = resolveImpactSelection(ctx, port, *d, *r.CompletedBase)
	}
	return err
}

func resolveImpactSelection(ctx context.Context, port bc.RepositoryEvidencePortPeer, d bc.WorkflowDispatch, s api.SnapshotSelection) (*bc.EvidenceScope, error) {
	x := bc.EvidenceExchange{InvocationId: d.InvocationId, RequestId: rand.Text()}
	call := &bc.RepositorySelectionResolutionCall{Caller: d.Caller, Exchange: x, SnapshotKey: s.SnapshotKey}
	if err := evidenceSend(ctx, port.ResolveSelection, call); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case reply := <-port.ResolvedSelection:
		if reply == nil || reply.Exchange != x || reply.TraceGraph != nil {
			return nil, errors.New("unmatched impact selection")
		}
		if reply.Blocker != nil && reply.Scope == nil {
			return nil, nil
		}
		if reply.Blocker != nil || reply.Scope == nil || reply.Scope.ProjectId != d.Caller.ProjectId || strings.TrimSpace(reply.Scope.SnapshotId) == "" {
			return nil, errors.New("unexpected impact scope")
		}
		return new(*reply.Scope), nil
	}
}
