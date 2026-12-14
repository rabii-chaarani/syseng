package artifactgeneration

import (
	"maps"
	"slices"
)

func sourceGoResolveImportNames(plan *sourceGoPlan) {
	sourceGoMarkAliasedImports(plan)
	sourceGoPropagate(plan)
	names := sourceGoPackageDeclarations(plan)
	for _, unit := range plan.units {
		if !unit.blocked {
			sourceGoAvoidPackageShadows(unit, names[unit.directory])
		}
	}
}

func sourceGoMarkAliasedImports(plan *sourceGoPlan) {
	for _, unit := range plan.units {
		refs := sourceGoActiveReferences(unit)
		directories := make(map[string]string)
		for _, name := range slices.Sorted(maps.Keys(refs)) {
			target := refs[name].unit
			if target.directory != unit.directory && sourceGoImportAliasConflict(directories, target) {
				unit.blocked, unit.complete = true, false
				unit.missing = append(unit.missing, "ambiguous Go import name "+target.packageName)
				break
			}
		}
	}
}

func sourceGoImportAliasConflict(directories map[string]string, target *sourceGoUnit) bool {
	previous, found := directories[target.packageName]
	directories[target.packageName] = target.directory
	return found && previous != target.directory
}
