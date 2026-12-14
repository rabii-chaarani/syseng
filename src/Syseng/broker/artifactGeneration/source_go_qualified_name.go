package artifactgeneration

import (
	"fmt"
	"slices"
	"strings"
)

func sourceGoNamespace(namespace []string) ([]string, error) {
	if len(namespace) == 0 {
		return nil, fmt.Errorf("owning namespaces are empty")
	}
	if slices.ContainsFunc(namespace, invalidGoName) {
		return nil, fmt.Errorf("unsafe Go namespace %q", namespace)
	}
	return namespace, nil
}

func sourceGoQualifiedName(name string) ([]string, error) {
	segments := strings.Split(name, "::")
	if len(segments) < 2 {
		return nil, fmt.Errorf("ambiguous qualified Go identity %q", name)
	}
	if slices.ContainsFunc(segments, invalidGoName) {
		return nil, fmt.Errorf("unsafe qualified Go identity %q", name)
	}
	return segments, nil
}

func invalidGoName(segment string) bool { return !sourceGoIdentifier(segment) }
