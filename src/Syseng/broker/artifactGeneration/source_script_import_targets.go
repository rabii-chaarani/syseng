package artifactgeneration

func sourceScriptReferenceTargets(unit *sourcePortableUnit) map[string]*sourcePortableDeclaration {
	targets := make(map[string]*sourcePortableDeclaration)
	for _, declaration := range unit.declarations {
		if !declaration.bodyReady {
			continue
		}
		for name, target := range declaration.refs {
			if target != nil && target.unit != unit {
				targets[name] = target
			}
		}
	}
	return targets
}

func sourceScriptLocalNames(unit *sourcePortableUnit) map[string]bool {
	used := make(map[string]bool, len(unit.declarations))
	for _, declaration := range unit.declarations {
		used[declaration.name] = true
		for _, parameter := range declaration.inputs {
			used[parameter.name] = true
		}
	}
	return used
}
