package artifactgeneration

import (
	"fmt"
	"maps"
	"slices"
)

func sourceGoModules(plan *sourceGoPlan, module func(string) (sourceGoModuleIdentity, error)) error {
	directories := sourceGoDependencyDirectories(plan)
	identities, err := sourceGoReadModules(directories, module)
	if err != nil {
		return err
	}
	sourceGoApplyModules(plan, identities)
	return nil
}

func sourceGoDependencyDirectories(plan *sourceGoPlan) []string {
	directories := make(map[string]struct{})
	for _, unit := range plan.units {
		for _, target := range sourceGoActiveReferences(unit) {
			if target.unit.directory != unit.directory {
				directories[unit.directory] = struct{}{}
				directories[target.unit.directory] = struct{}{}
			}
		}
	}
	return slices.Sorted(maps.Keys(directories))
}

func sourceGoReadModules(directories []string, module func(string) (sourceGoModuleIdentity, error)) (map[string]sourceGoModuleIdentity, error) {
	identities := make(map[string]sourceGoModuleIdentity, len(directories))
	for _, directory := range directories {
		identity, err := module(directory)
		if err != nil {
			return nil, fmt.Errorf("read Go module for %s: %w", directory, err)
		}
		identities[directory] = identity
	}
	return identities, nil
}
