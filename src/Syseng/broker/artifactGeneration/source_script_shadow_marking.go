package artifactgeneration

import "fmt"

func sourceScriptMarkShadowedCalls(plan *sourcePortablePlan) {
	for _, unit := range plan.units {
		if unit.blocked {
			continue
		}
		for _, declaration := range unit.declarations {
			if !declaration.bodyReady {
				continue
			}
			target := sourceScriptShadowedLocalCall(declaration.body, unit, declaration)
			if target == nil {
				continue
			}
			declaration.bodyReady, declaration.dependencyIncomplete = false, true
			sourcePortableAddMissing(unit, fmt.Sprintf("local call %s is shadowed by input %q in %s", target.evidence.QualifiedName, target.name, declaration.evidence.QualifiedName))
		}
	}
}
