package broker

import (
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkedRepositoryScope(result *brokercontracts.RepositorySelectionResolutionResult, exchange brokercontracts.EvidenceExchange,
	caller contracts.AuthenticatedCaller,
) (brokercontracts.EvidenceScope, error) {
	var empty brokercontracts.EvidenceScope
	if result == nil || result.Exchange != exchange || result.Blocker != nil || result.Scope == nil {
		return empty, errors.New("registered repository selection did not resolve to an immutable scope")
	}
	scope := *result.Scope
	if scope.ProjectId != caller.ProjectId || strings.TrimSpace(scope.SnapshotId) == "" {
		return empty, errors.New("registered repository selection returned an out-of-scope snapshot")
	}
	return scope, nil
}
