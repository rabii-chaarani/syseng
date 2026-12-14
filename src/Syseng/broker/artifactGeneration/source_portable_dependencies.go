package artifactgeneration

import "slices"

func sourcePortableDependencies(plan *sourcePortablePlan, declaration *sourcePortableDeclaration) []*sourcePortableDeclaration {
	targets := make(map[string]*sourcePortableDeclaration)
	for name, target := range declaration.refs {
		targets[name] = target
	}
	for _, name := range declaration.evidence.RequiredDefinitions {
		if target := plan.symbols[name]; target != nil {
			targets[name] = target
		}
	}
	names := make([]string, 0, len(targets))
	for name := range targets {
		names = append(names, name)
	}
	slices.Sort(names)
	result := make([]*sourcePortableDeclaration, 0, len(names))
	for _, name := range names {
		result = append(result, targets[name])
	}
	return result
}
