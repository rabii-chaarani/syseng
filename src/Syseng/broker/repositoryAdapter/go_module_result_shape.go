package repositoryAdapter

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validGoModuleResult(module contracts.GoModuleObservation) bool {
	switch module.Status {
	case contracts.GoModuleStatusResolved:
		return module.Root != nil && module.ModulePath != nil && strings.TrimSpace(*module.ModulePath) != "" &&
			module.Gap == nil && moduleRootEncloses(*module.Root, module.PackageDirectory)
	case contracts.GoModuleStatusUnavailable:
		return module.Root == nil && module.ModulePath == nil && module.Gap != nil && strings.TrimSpace(*module.Gap) != ""
	default:
		return false
	}
}
