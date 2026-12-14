package artifactgeneration

func sourceGoModuleGap(unit *sourceGoUnit, target *sourceGoDeclaration, reason string) {
	unit.complete = false
	unit.missing = append(unit.missing, reason+": "+target.evidence.QualifiedName)
	for _, declaration := range unit.declarations {
		if declaration.refs[target.evidence.QualifiedName] != nil {
			declaration.bodyReady = false
		}
	}
}
