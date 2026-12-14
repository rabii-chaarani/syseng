package artifactgeneration

func sourcePortableRecordBlockedReferences(plan *sourcePortablePlan) {
	for _, unit := range plan.units {
		for _, declaration := range unit.declarations {
			for _, target := range sourcePortableDependencies(plan, declaration) {
				if target.unit.blocked {
					sourcePortableAddMissing(unit, "required declaration is blocked: "+target.evidence.QualifiedName)
				}
			}
		}
	}
}
