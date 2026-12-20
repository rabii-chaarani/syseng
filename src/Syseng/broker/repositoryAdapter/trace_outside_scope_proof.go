package repositoryAdapter

import (
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validOutsideScopeProof(lookup *bc.TraceEndpointLookupResult, ids map[string]struct{}) bool {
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
