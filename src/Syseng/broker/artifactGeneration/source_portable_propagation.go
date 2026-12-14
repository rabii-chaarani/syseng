package artifactgeneration

func sourcePortablePropagate(plan *sourcePortablePlan) {
	for {
		changed := false
		for _, unit := range plan.units {
			changed = sourcePortablePropagateUnit(plan, unit) || changed
		}
		if !changed {
			return
		}
	}
}
