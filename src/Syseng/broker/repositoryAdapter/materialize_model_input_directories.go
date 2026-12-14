package repositoryAdapter

import (
	"path"
	"sort"
)

func materializedModelDirectories(sources []modelInputSource) []string {
	directories := map[string]struct{}{".": {}}
	for _, source := range sources {
		for parent := path.Dir(source.path); parent != "."; parent = path.Dir(parent) {
			directories[parent] = struct{}{}
		}
	}
	ordered := make([]string, 0, len(directories))
	for directory := range directories {
		ordered = append(ordered, directory)
	}
	sort.Slice(ordered, func(i, j int) bool { return len(ordered[i]) > len(ordered[j]) })
	return ordered
}
