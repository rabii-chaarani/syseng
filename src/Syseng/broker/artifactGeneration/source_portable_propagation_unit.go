package artifactgeneration

func sourcePortablePropagateUnit(plan *sourcePortablePlan, unit *sourcePortableUnit) bool {
	if unit.blocked {
		return false
	}
	blockedBodies, changed := 0, false
	for _, declaration := range unit.declarations {
		updated, blocked := sourcePortablePropagateDeclaration(plan, unit, declaration)
		changed = updated || changed
		if blocked {
			blockedBodies++
		}
	}
	if len(unit.declarations) != 0 && blockedBodies == len(unit.declarations) {
		sourcePortableBlockUnit(unit, "all source declarations are blocked by dependencies")
		return true
	}
	return changed
}
