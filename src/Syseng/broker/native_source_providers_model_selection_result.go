package broker

import (
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validatedNativeModelSelection(result *brokercontracts.ModelSelectionResolutionResult, exchange brokercontracts.EvidenceExchange,
	scope brokercontracts.EvidenceScope, entry string,
) (*brokercontracts.BoundModelSelection, *brokercontracts.SourceGenerationSelectionReadFailure, error) {
	if result == nil || result.Exchange != exchange || result.Blocker != nil || (result.Bound == nil) == (result.ReadFailure == nil) {
		return nil, nil, errors.New("ModelAdapter did not return one bound selection or verified read failure")
	}
	if result.Bound != nil {
		if result.Bound.Scope != scope || result.Bound.ModelEntry != entry {
			return nil, nil, errors.New("ModelAdapter returned a selection outside the resolved snapshot and entry")
		}
		return result.Bound, nil, nil
	}
	return nativeSourceReadFailure(result.ReadFailure, exchange, scope, entry)
}
