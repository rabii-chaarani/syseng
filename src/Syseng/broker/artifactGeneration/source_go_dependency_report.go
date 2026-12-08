package artifactgeneration

func sourceGoRecordBlockedReferences(plan *sourceGoPlan) {
	for _, unit := range plan.units {
		for _, declaration := range unit.declarations {
			sourceGoRecordBlockedDeclaration(plan, declaration)
		}
	}
}

func sourceGoRecordBlockedDeclaration(plan *sourceGoPlan, declaration *sourceGoDeclaration) {
	unit := declaration.unit
	for name, target := range sourceGoDeclarationDependencies(plan, declaration) {
		if target.unit.blocked && target.unit != unit {
			unit.missing = append(unit.missing, "required declaration is blocked: "+name)
		}
	}
}
