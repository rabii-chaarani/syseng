package broker

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// One lookup and at most one completed comparison per admitted invocation.
type impactExchange struct{ lookup, comparison bool }

func (e *impactExchange) accept(d bc.WorkflowDispatch, c *bc.RepositoryEvidenceCall) bool {
	request, enriched := d.Request.(api.AssessChangeImpactWithEvidenceCall)
	if !enriched {
		return c.Uc12 == nil
	}
	if !bc.ImpactEvidenceEnabled() || c.Exchange != nil || !slices.Equal(c.Selection, request.Targets) {
		return false
	}
	switch q := c.Uc12.(type) {
	case bc.ReadImpactSnapshot:
		if e.lookup {
			return false
		}
		e.lookup = true
	case bc.CompareCompletedImpactChange:
		if !e.lookup || e.comparison || d.CompletedBaseScope == nil || q.Base != *d.CompletedBaseScope {
			return false
		}
		e.comparison = true
	default:
		return false
	}
	return true
}

func (e impactExchange) matches(d bc.WorkflowDispatch, q api.AssessChangeImpactWithEvidenceCall, r api.WorkflowReply) bool {
	reply, ok := r.(api.ChangeImpactEvidenceReply)
	if !ok || reply.Kind != q.Kind || !bc.ImpactEvidenceEnabled() {
		return false
	}
	if reply.SnapshotId != nil && (!e.lookup || d.RepositoryEvidenceScope == nil || *reply.SnapshotId != d.RepositoryEvidenceScope.SnapshotId) {
		return false
	}
	if reply.BaseSnapshotId != nil && (!e.comparison || d.CompletedBaseScope == nil || *reply.BaseSnapshotId != d.CompletedBaseScope.SnapshotId) {
		return false
	}
	if reply.AppliedProposal != nil && (q.Proposal == nil || q.Kind != api.ImpactChangeKindProposed) {
		return false
	}
	return reply.Incomplete || (reply.SnapshotId != nil && (reply.AppliedProposal != nil || reply.BaseSnapshotId != nil))
}
