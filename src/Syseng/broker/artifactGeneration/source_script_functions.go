package artifactgeneration

func sourceScriptFunctions(unit *sourcePortableUnit, aliases map[string]string) ([]sourceScriptFunction, bool, []string, error) {
	functions := make([]sourceScriptFunction, 0, len(unit.declarations))
	missing := make([]string, 0)
	complete := unit.complete
	for _, declaration := range unit.declarations {
		function, err := sourceScriptSignature(declaration)
		if err != nil {
			return nil, false, append(missing, err.Error()), err
		}
		function.Statement, complete, missing = sourceScriptBody(declaration, unit, aliases, complete, missing)
		functions = append(functions, function)
	}
	return functions, complete, missing, nil
}

func sourceScriptBody(declaration *sourcePortableDeclaration, unit *sourcePortableUnit, aliases map[string]string, complete bool, missing []string) (string, bool, []string) {
	if !declaration.bodyReady {
		return sourceScriptStubStatement(declaration, unit, aliases), false, missing
	}
	expression, err := sourceScriptExpression(declaration.body, unit, declaration, aliases)
	if err != nil {
		missing = append(missing, declaration.evidence.QualifiedName+": "+err.Error())
		return sourceScriptStubStatement(declaration, unit, aliases), false, missing
	}
	return "return " + expression + ";", complete, missing
}
