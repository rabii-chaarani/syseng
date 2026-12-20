package artifactgeneration

func sourceGoPackageDeclarations(plan *sourceGoPlan) map[string]map[string]bool {
	names := make(map[string]map[string]bool)
	for _, unit := range plan.units {
		if !unit.blocked {
			sourceGoAddPackageDeclarations(names, unit)
		}
	}
	return names
}

func sourceGoAddPackageDeclarations(names map[string]map[string]bool, unit *sourceGoUnit) {
	if names[unit.directory] == nil {
		names[unit.directory] = make(map[string]bool)
	}
	for _, declaration := range unit.declarations {
		names[unit.directory][declaration.name] = true
	}
}
