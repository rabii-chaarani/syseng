package artifactgeneration

func sourcePortablePropagateDeclaration(plan *sourcePortablePlan, unit *sourcePortableUnit, declaration *sourcePortableDeclaration) (updated, blocked bool) {
	if declaration.dependencyBlocked {
		return false, true
	}
	if !declaration.bodyReady {
		return false, false
	}
	incomplete := declaration.dependencyIncomplete
	for _, target := range sourcePortableDependencies(plan, declaration) {
		if target.unit.blocked {
			declaration.bodyReady, declaration.dependencyBlocked = false, true
			sourcePortableAddMissing(unit, "required declaration is blocked: "+target.evidence.QualifiedName)
			return true, true
		}
		incomplete = incomplete || !target.bodyReady || target.dependencyIncomplete
	}
	if incomplete && !declaration.dependencyIncomplete {
		declaration.dependencyIncomplete = true
		sourcePortableAddMissing(unit, "required declaration is incomplete: "+declaration.evidence.QualifiedName)
		return true, false
	}
	return false, false
}
