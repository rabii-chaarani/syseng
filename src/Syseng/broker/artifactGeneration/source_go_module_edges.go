package artifactgeneration

import "cmp"

func sourceGoApplyModules(plan *sourceGoPlan, identities map[string]sourceGoModuleIdentity) {
	for _, unit := range plan.units {
		for _, target := range sourceGoActiveReferences(unit) {
			if target.unit.directory != unit.directory {
				sourceGoApplyModuleEdge(unit, target, identities[unit.directory], identities[target.unit.directory])
			}
		}
	}
}

func sourceGoApplyModuleEdge(unit *sourceGoUnit, target *sourceGoDeclaration, consumer, imported sourceGoModuleIdentity) {
	switch {
	case consumer.gap != "" || imported.gap != "":
		sourceGoModuleGap(unit, target, cmp.Or(consumer.gap, imported.gap))
	case consumer.root != imported.root || consumer.module != imported.module:
		sourceGoModuleGap(unit, target, "cross-package Go module identity differs")
	case !sourceGoImportVisible(consumer.importPath, imported.importPath):
		sourceGoModuleGap(unit, target, "Go internal package is outside the importing path")
	default:
		unit.imports[target.unit.directory] = imported.importPath
	}
}
