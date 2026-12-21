package modeladapter

import (
	"fmt"
	"strings"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func validateScaffoldPaths(components []facts.ModelledComponent) error {
	seen := make(map[string]string, len(components))
	for _, component := range components {
		if err := validateScaffoldPath(component, seen); err != nil {
			return err
		}
	}
	return nil
}

func validateScaffoldPath(component facts.ModelledComponent, seen map[string]string) error {
	if err := validateScaffoldName(component.ComponentName); err != nil {
		return err
	}
	for _, owner := range component.OwningComponents {
		if err := validateScaffoldName(owner); err != nil {
			return err
		}
	}
	path := scaffoldPath(component)
	key := strings.ToLower(path)
	if existing, found := seen[key]; found {
		return fmt.Errorf("portable scaffold path %q is ambiguous with %q", path, existing)
	}
	seen[key] = path
	return nil
}

func scaffoldPath(component facts.ModelledComponent) string {
	segments := append(append([]string(nil), component.OwningComponents...), component.ComponentName)
	return strings.Join(segments, "/")
}
