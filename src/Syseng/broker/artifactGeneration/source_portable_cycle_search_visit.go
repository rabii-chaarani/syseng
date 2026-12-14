package artifactgeneration

func (search *sourcePortableCycleSearch) visit(plan *sourcePortablePlan, declaration *sourcePortableDeclaration) {
	search.state[declaration], search.positions[declaration] = 1, len(search.stack)
	search.stack = append(search.stack, declaration)
	for _, target := range sourcePortableDependencies(plan, declaration) {
		search.follow(plan, target)
	}
	search.stack = search.stack[:len(search.stack)-1]
	delete(search.positions, declaration)
	search.state[declaration] = 2
}
