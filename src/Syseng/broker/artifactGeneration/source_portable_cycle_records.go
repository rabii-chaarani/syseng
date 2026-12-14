package artifactgeneration

func (search *sourcePortableCycleSearch) recordCycles() {
	for declaration := range search.cyclic {
		declaration.bodyReady, declaration.dependencyBlocked = false, true
		sourcePortableAddMissing(declaration.unit, "source dependency cycle includes "+declaration.evidence.QualifiedName)
	}
}
