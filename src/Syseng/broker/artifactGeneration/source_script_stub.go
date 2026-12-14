package artifactgeneration

func sourceScriptStubStatement(declaration *sourcePortableDeclaration, unit *sourcePortableUnit, aliases map[string]string) string {
	for _, input := range declaration.inputs {
		if input.name == "Error" {
			return "throw \"unimplemented\";"
		}
	}
	for _, candidate := range unit.declarations {
		if candidate.name == "Error" {
			return "throw \"unimplemented\";"
		}
	}
	for _, alias := range aliases {
		if alias == "Error" {
			return "throw \"unimplemented\";"
		}
	}
	return "throw new Error(\"unimplemented\");"
}
