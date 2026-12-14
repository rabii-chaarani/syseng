package artifactgeneration

import (
	"path"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// The provider reply has already established the module fields and enclosure
// of the assessed directory. Append only that repository-relative package.
func sourceGoModuleIdentityFor(observation brokercontracts.GoModuleObservation) sourceGoModuleIdentity {
	if observation.Status == brokercontracts.GoModuleStatusUnavailable {
		return sourceGoModuleIdentity{gap: *observation.Gap}
	}
	root, module := *observation.Root, *observation.ModulePath
	relative := observation.PackageDirectory
	switch {
	case root == ".":
	case root == relative:
		relative = ""
	default:
		relative = strings.TrimPrefix(relative, root+"/")
	}
	importPath := path.Join(module, relative)
	if !supportedGoDirectory(importPath) {
		return sourceGoModuleIdentity{gap: "Go import path is not portable: " + importPath}
	}
	return sourceGoModuleIdentity{root: root, module: module, importPath: importPath}
}
