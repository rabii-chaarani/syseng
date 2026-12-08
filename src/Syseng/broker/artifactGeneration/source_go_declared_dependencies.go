package artifactgeneration

import "maps"

func sourceGoDeclarationDependencies(plan *sourceGoPlan, declaration *sourceGoDeclaration) map[string]*sourceGoDeclaration {
	targets := make(map[string]*sourceGoDeclaration)
	maps.Copy(targets, declaration.refs)
	for _, name := range declaration.evidence.RequiredDefinitions {
		if target := plan.symbols[name]; target != nil {
			targets[name] = target
		}
	}
	return targets
}
