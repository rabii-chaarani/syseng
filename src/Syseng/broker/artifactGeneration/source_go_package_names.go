package artifactgeneration

func sourceGoAvoidPackageShadows(unit *sourceGoUnit, names map[string]bool) {
	for _, declaration := range unit.declarations {
		if declaration.bodyReady {
			sourceGoAvoidDeclarationShadow(unit, declaration, names)
		}
	}
}

func sourceGoAvoidDeclarationShadow(unit *sourceGoUnit, declaration *sourceGoDeclaration, names map[string]bool) {
	for _, reference := range declaration.refs {
		if reference.unit.directory != unit.directory && names[reference.unit.packageName] {
			unit.complete = false
			declaration.bodyReady = false
			unit.missing = append(unit.missing, "Go import name conflicts with package declaration "+reference.unit.packageName)
		}
	}
}
