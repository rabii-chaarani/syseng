package artifactgeneration

import (
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func boundModuleFacts(selection brokercontracts.BoundModelSelection, exchange brokercontracts.EvidenceExchange, directory string, observed *brokercontracts.RepositoryEvidenceResult) (brokercontracts.GoModuleObservation, error) {
	var empty brokercontracts.GoModuleObservation
	if observed == nil || !matchesSourceExchange(observed.Exchange, observed.Scope, exchange, selection) {
		return empty, errors.New("UC05 module observation does not match its exchange and scope")
	}
	if observed.MatchedModel != nil && *observed.MatchedModel != selection {
		return empty, errors.New("UC05 module observation refers to a different model selection")
	}
	module := observed.GoModule
	if module == nil || module.PackageDirectory != directory {
		return empty, errors.New("UC05 module observation does not match the requested package")
	}
	if !validGoModuleObservation(*module) {
		return empty, errors.New("UC05 repository provider returned contradictory module evidence")
	}
	return *module, nil
}
