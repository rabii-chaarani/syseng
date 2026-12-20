package artifactgeneration

func sourceGoCheckRequiredDefinitions(plan *sourceGoPlan, unit *sourceGoUnit) {
	for _, declaration := range unit.declarations {
		if declaration.evidence.Body != nil {
			sourceGoCheckDeclarationRequirements(plan, unit, declaration)
		}
	}
}

func sourceGoCheckDeclarationRequirements(plan *sourceGoPlan, unit *sourceGoUnit, declaration *sourceGoDeclaration) {
	for _, name := range declaration.evidence.RequiredDefinitions {
		if _, scalar := sourceGoType(name); !scalar && plan.symbols[name] == nil {
			declaration.missingDefinition, unit.complete = true, false
			unit.missing = append(unit.missing, name)
		}
	}
}
