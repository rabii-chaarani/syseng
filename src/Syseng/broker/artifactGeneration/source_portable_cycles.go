package artifactgeneration

func sourcePortableMarkCycles(plan *sourcePortablePlan) {
	search := &sourcePortableCycleSearch{
		state:     make(map[*sourcePortableDeclaration]uint8),
		positions: make(map[*sourcePortableDeclaration]int),
		cyclic:    make(map[*sourcePortableDeclaration]struct{}),
	}
	for _, unit := range plan.units {
		search.visitUnit(plan, unit)
	}
	search.recordCycles()
}

func (search *sourcePortableCycleSearch) visitUnit(plan *sourcePortablePlan, unit *sourcePortableUnit) {
	if unit.blocked {
		return
	}
	for _, declaration := range unit.declarations {
		if declaration.bodyReady && search.state[declaration] == 0 {
			search.visit(plan, declaration)
		}
	}
}
