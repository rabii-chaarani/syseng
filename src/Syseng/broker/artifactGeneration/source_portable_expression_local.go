package artifactgeneration

func sourcePortableLocal(value string, declaration *sourcePortableDeclaration) (sourcePortableParameter, bool) {
	for _, input := range declaration.inputs {
		if value == declaration.evidence.QualifiedName+"::"+input.name {
			return input, true
		}
	}
	return sourcePortableParameter{}, false
}
