package artifactgeneration

func sourcePortableBodies(plan *sourcePortablePlan) {
	for _, unit := range plan.units {
		if unit.blocked || sourcePortableStopOnModelGap(unit) {
			continue
		}
		sourcePortableCheckRequiredDefinitions(plan, unit)
		for _, declaration := range unit.declarations {
			if reason := sourcePortableBuildBody(plan, unit, declaration); reason != "" {
				sourcePortableAddMissing(unit, reason)
			}
		}
	}
}
