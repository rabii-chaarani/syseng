package artifactgeneration

import "strings"

type sourcePortablePathClaim struct {
	unit     *sourcePortableUnit
	spelling string
	module   bool
}

func sourcePortableMarkCollisions(plan *sourcePortablePlan, extension string) {
	for prefix, claims := range sourcePortablePathClaims(plan.units, extension) {
		reason := sourcePortableCollision(prefix, claims)
		if reason != "" {
			for _, claim := range claims {
				sourcePortableBlockUnit(claim.unit, reason)
			}
		}
	}
	sourcePortableMarkCycles(plan)
	sourcePortablePropagate(plan)
	sourcePortableRecordBlockedReferences(plan)
}

func sourcePortablePathClaims(units []*sourcePortableUnit, extension string) map[string][]sourcePortablePathClaim {
	paths := make(map[string][]sourcePortablePathClaim)
	for _, unit := range units {
		if unit.blocked || unit.outputPath(extension) == "" {
			continue
		}
		for position := range unit.pathSegments {
			prefix := strings.Join(unit.pathSegments[:position+1], "/")
			key := strings.ToLower(prefix)
			paths[key] = append(paths[key], sourcePortablePathClaim{
				unit: unit, spelling: prefix, module: position+1 == len(unit.pathSegments),
			})
		}
	}
	return paths
}
