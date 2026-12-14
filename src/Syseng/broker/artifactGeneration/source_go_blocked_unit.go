package artifactgeneration

func sourceGoBlockUnit(unit *sourceGoUnit, reason string) {
	unit.blocked, unit.complete = true, false
	unit.missing = append(unit.missing, reason)
}

func sourceGoActiveUnits(plan *sourceGoPlan) []*sourceGoUnit {
	active := make([]*sourceGoUnit, 0, len(plan.units))
	for _, unit := range plan.units {
		if !unit.blocked {
			active = append(active, unit)
		}
	}
	return active
}
