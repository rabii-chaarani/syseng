package artifactgeneration

func sourceGoPropagatePass(plan *sourceGoPlan) bool {
	changed := false
	for _, unit := range sourceGoActiveUnits(plan) {
		if sourceGoUpdateUnit(plan, unit) {
			changed = true
		}
	}
	return changed
}

func sourceGoUpdateUnit(plan *sourceGoPlan, unit *sourceGoUnit) bool {
	changed := false
	blockedBodies := 0
	for _, declaration := range unit.declarations {
		if declaration.bodyReady && sourceGoUpdateDeclaration(plan, declaration) {
			changed = true
		}
		if declaration.dependencyBlocked {
			blockedBodies++
		}
	}
	if blockedBodies == len(unit.declarations) {
		unit.blocked, unit.complete = true, false
		return true
	}
	return changed
}
