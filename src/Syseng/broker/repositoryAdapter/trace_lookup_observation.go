package repositoryAdapter

import (
	"reflect"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func scopedTraceLookup(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, unavailable bool) contracts.RepositoryEvidenceResult {
	lookup := observed.TraceSelection
	if lookup == nil || !reflect.DeepEqual(lookup.PinnedSelection, *call.TraceSelection) {
		return repositoryCallGap(call, "UC09 repository lookup does not match the requested selection")
	}
	if !validTraceProof(lookup) {
		return repositoryCallGap(call, "UC09 endpoint proof does not match the observed identities")
	}
	if unavailable && (lookup.Complete || len(lookup.EstablishedEndpointIds) != 0 || lookup.UniqueEndpointId != nil || lookup.OutsideScope != nil) {
		return repositoryCallGap(call, "UC09 unavailable graph lookup contains unestablished endpoint evidence")
	}
	return cloneTraceObservation(observed)
}
