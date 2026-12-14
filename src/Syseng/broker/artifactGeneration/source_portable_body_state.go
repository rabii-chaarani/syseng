package artifactgeneration

func sourcePortableStopOnModelGap(unit *sourcePortableUnit) bool {
	if !unit.modelGap || !sourcePortableHasBody(unit) {
		return false
	}
	sourcePortableBlockUnit(unit, "unresolved provider dependencies prevent source emission")
	return true
}
