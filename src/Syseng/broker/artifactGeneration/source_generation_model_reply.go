package artifactgeneration

import (
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func boundSourceFacts(selection brokercontracts.BoundModelSelection, exchange brokercontracts.EvidenceExchange, observed *brokercontracts.ModelEvidenceResult) ([]brokercontracts.SourceGenerationUnit, bool, error) {
	if observed == nil || !matchesSourceExchange(observed.Exchange, observed.Scope, exchange, selection) {
		return nil, false, errors.New("UC05 model observation does not match its exchange and scope")
	}
	facts, failure := observed.SourceGeneration, observed.SourceGenerationReadFailure
	if observed.Blocker != nil || (facts == nil) == (failure == nil) {
		return nil, false, errors.New("UC05 model provider returned no unique bound result")
	}
	if failure != nil {
		if failure.Scope != selection.Scope || failure.Reason == "" {
			return nil, false, errors.New("UC05 model read failure is missing verified evidence")
		}
		return nil, false, nil
	}
	if facts.Selection != selection {
		return nil, false, errors.New("UC05 model facts are for a different entry or snapshot")
	}
	return facts.Units, true, nil
}
