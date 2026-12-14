package artifactgeneration

func sourceGoUpdateDeclaration(plan *sourceGoPlan, declaration *sourceGoDeclaration) bool {
	incomplete := declaration.dependencyIncomplete
	for _, target := range sourceGoDeclarationDependencies(plan, declaration) {
		if target.unit.blocked {
			sourceGoBlockBody(declaration)
			return true
		}
		incomplete = incomplete || !target.bodyReady || target.dependencyIncomplete
	}
	if incomplete == declaration.dependencyIncomplete {
		return false
	}
	declaration.dependencyIncomplete, declaration.unit.complete = true, false
	return true
}

func sourceGoBlockBody(declaration *sourceGoDeclaration) {
	declaration.bodyReady, declaration.dependencyBlocked = false, true
	declaration.unit.complete = false
}
