package artifactgeneration

func (search *sourcePortableCycleSearch) follow(plan *sourcePortablePlan, target *sourcePortableDeclaration) {
	if target.unit.blocked || !target.bodyReady {
		return
	}
	switch search.state[target] {
	case 0:
		search.visit(plan, target)
	case 1:
		search.markCycle(target)
	}
}
