package artifactgeneration

import (
	"slices"
)

func sourceGoSortedUnique(values []string) []string {
	result := slices.DeleteFunc(slices.Clone(values), func(value string) bool { return value == "" })
	slices.Sort(result)
	return slices.Compact(result)
}
