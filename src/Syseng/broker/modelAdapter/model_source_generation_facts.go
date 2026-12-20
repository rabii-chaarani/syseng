package modeladapter

import (
	"maps"
	"slices"
)

type sourceGenerationFacts struct {
	definitionID string
	required     map[string]struct{}
	dependencies map[string]struct{}
	unresolved   map[string]struct{}
	gaps         []string
}

func newSourceGenerationFacts(definitionID string) sourceGenerationFacts {
	return sourceGenerationFacts{
		definitionID: definitionID,
		required:     make(map[string]struct{}), dependencies: make(map[string]struct{}), unresolved: make(map[string]struct{}),
	}
}

func appendUnique(values []string, value string) []string {
	if value == "" || slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}

func appendUniqueStrings(values, additions []string) []string {
	for _, value := range additions {
		values = appendUnique(values, value)
	}
	return values
}

func sortedSourceGenerationKeys(values map[string]struct{}) []string {
	keys := slices.Sorted(maps.Keys(values))
	if keys == nil {
		return []string{}
	}
	return keys
}
