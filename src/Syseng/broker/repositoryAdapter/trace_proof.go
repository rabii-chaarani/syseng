package repositoryAdapter

import (
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Multiple observations of the same endpoint still establish one identity.
// Keep the original sequence intact for downstream evidence consumers.
func validTraceProof(lookup *bc.TraceEndpointLookupResult) bool {
	ids, valid := establishedTraceIdentities(lookup.EstablishedEndpointIds)
	return valid && validUniqueTraceProof(lookup.UniqueEndpointId, ids) && validOutsideScopeProof(lookup, ids)
}

func establishedTraceIdentities(established []string) (map[string]struct{}, bool) {
	ids := make(map[string]struct{})
	for _, id := range established {
		if strings.TrimSpace(id) == "" {
			return nil, false
		}
		ids[id] = struct{}{}
	}
	return ids, true
}

func validUniqueTraceProof(proof *string, ids map[string]struct{}) bool {
	if proof == nil {
		return true
	}
	_, found := ids[*proof]
	return found && len(ids) == 1
}
