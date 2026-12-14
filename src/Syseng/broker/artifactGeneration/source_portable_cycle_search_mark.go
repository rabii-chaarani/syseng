package artifactgeneration

func (search *sourcePortableCycleSearch) markCycle(target *sourcePortableDeclaration) {
	for _, member := range search.stack[search.positions[target]:] {
		search.cyclic[member] = struct{}{}
	}
}
