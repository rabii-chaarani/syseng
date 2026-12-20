package artifactgeneration

func sourcePortableCheckIndexedUnit(unit *sourcePortableUnit) {
	if len(unit.declarations) == 0 {
		unit.blocked, unit.complete = true, false
		return
	}
	names := make(map[string]bool, len(unit.declarations))
	for _, declaration := range unit.declarations {
		if names[declaration.name] {
			sourcePortableBlockUnit(unit, "duplicate projected declaration: "+declaration.name)
		}
		names[declaration.name] = true
	}
}
