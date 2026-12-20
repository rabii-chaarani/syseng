package repositoryAdapter

import (
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Multiple observations of the same endpoint still establish one identity.
// Keep the original sequence intact for downstream evidence consumers.
func validTraceProof(lookup *bc.TraceEndpointLookupResult) bool {
	ids := make(map[string]struct{})
	for _, id := range lookup.EstablishedEndpointIds {
		if strings.TrimSpace(id) == "" {
			return false
		}
		ids[id] = struct{}{}
	}
	if proof := lookup.UniqueEndpointId; proof != nil {
		if _, found := ids[*proof]; !found || len(ids) != 1 {
			return false
		}
	}
	outside := lookup.OutsideScope
	if outside == nil {
		return true
	}
	if !lookup.Complete && lookup.UniqueEndpointId == nil {
		return false
	}
	_, found := ids[outside.EndpointId]
	return found && len(ids) == 1 && strings.TrimSpace(outside.ScopeEvidenceId) != ""
}
