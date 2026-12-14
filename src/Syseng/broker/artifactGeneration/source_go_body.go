package artifactgeneration

func sourceGoBodies(plan *sourceGoPlan) {
	for _, unit := range plan.units {
		if !unit.blocked {
			sourceGoUnitBodies(plan, unit)
		}
	}
}

func sourceGoUnitBodies(plan *sourceGoPlan, unit *sourceGoUnit) {
	for _, declaration := range unit.declarations {
		if unit.modelGap && declaration.evidence.Body != nil {
			unit.blocked, unit.complete = true, false
			return
		}
		if declaration.evidence.Body == nil || declaration.missingDefinition {
			unit.complete = false
			continue
		}
		sourceGoBodyDeclaration(plan, unit, declaration)
	}
}
