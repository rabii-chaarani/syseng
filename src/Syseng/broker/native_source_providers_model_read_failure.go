package broker

import (
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func nativeSourceReadFailure(failure *brokercontracts.ModelSelectionReadFailure, exchange brokercontracts.EvidenceExchange,
	scope brokercontracts.EvidenceScope, entry string,
) (*brokercontracts.BoundModelSelection, *brokercontracts.SourceGenerationSelectionReadFailure, error) {
	if failure.Scope != scope || strings.TrimSpace(failure.Reason) == "" {
		return nil, nil, errors.New("ModelAdapter read failure does not prove the resolved scope")
	}
	return nil, &brokercontracts.SourceGenerationSelectionReadFailure{Exchange: exchange, ModelEntry: entry, Observation: *failure}, nil
}
