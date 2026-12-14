package artifactgeneration

func sourcePortableCheckRequiredDefinitions(plan *sourcePortablePlan, unit *sourcePortableUnit) {
	for _, declaration := range unit.declarations {
		if declaration.evidence.Body == nil {
			continue
		}
		for _, name := range declaration.evidence.RequiredDefinitions {
			if sourcePortableResolvedType(name) {
				continue
			}
			if target, declared := plan.symbols[name]; !declared || target == nil {
				declaration.missingDefinition = true
				sourcePortableAddMissing(unit, "unresolved required definition: "+name)
			}
		}
	}
}
