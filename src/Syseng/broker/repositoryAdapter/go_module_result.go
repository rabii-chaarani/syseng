package repositoryAdapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func scopedGoModuleResult(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	if observed.Exchange == nil || *observed.Exchange != *call.Exchange {
		return repositoryGap(call.Scope, "UC05 Go module observation does not match the request exchange")
	}
	module := observed.GoModule
	if module == nil || module.PackageDirectory != *call.GoPackageDirectory || !goModuleBindingMatches(call, observed) {
		return repositoryGap(call.Scope, "UC05 Go module observation does not match the requested evidence")
	}
	if !validGoModuleResult(*module) {
		return repositoryGap(call.Scope, "UC05 Go module observation has no unique attributable outcome")
	}
	return goModuleReceipt(call, *module)
}

func goModuleReceipt(call contracts.RepositoryEvidenceCall, module contracts.GoModuleObservation) contracts.RepositoryEvidenceResult {
	exchange := *call.Exchange
	return contracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: &exchange, GoModule: &module}
}
