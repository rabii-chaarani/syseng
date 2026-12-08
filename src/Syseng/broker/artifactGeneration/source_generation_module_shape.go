package artifactgeneration

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func validGoModuleObservation(module brokercontracts.GoModuleObservation) bool {
	switch module.Status {
	case brokercontracts.GoModuleStatusResolved:
		return module.Root != nil && module.ModulePath != nil && validSourceGoModulePath(*module.ModulePath) && module.Gap == nil &&
			sourceModuleRootContains(*module.Root, module.PackageDirectory)
	case brokercontracts.GoModuleStatusUnavailable:
		return module.Root == nil && module.ModulePath == nil && module.Gap != nil && *module.Gap != ""
	}
	return false
}
