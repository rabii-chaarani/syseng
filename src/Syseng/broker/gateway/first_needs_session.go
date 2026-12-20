package gateway

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (run *firstRun) validGrant(q FirstUseRequest, g FirstUseGrant) bool {
	state := g.State
	if g.Request != q || state.Base.Scope.ProjectId != q.Interview.Caller.ProjectId || state.PolicyRevision != run.authority.revision {
		return false
	}
	if slices.Contains([]string{state.Base.ModelEntry, state.Base.Scope.SnapshotId, state.ProofID, state.ProofRevision, state.Version}, "") {
		return false
	}
	s := g.Session
	if s.Exchange != q.Exchange || !run.lane(q, s.Dispatch, bc.UC01ManagedChannelAgentDispatch) || !run.lane(q, s.Observation, bc.UC01ManagedChannelHostObservation) {
		return false
	}
	return separateLanes(s) && validFirstWorker(g)
}
