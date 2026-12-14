package repositoryAdapter

import (
	"fmt"
	"path"
)

type modelInputChild struct {
	directory bool
}

func expectedMaterializedChildren(sources []modelInputSource) (map[string]map[string]modelInputChild, error) {
	expected := make(map[string]map[string]modelInputChild)
	for _, source := range sources {
		components, err := validateGitRelativePath(source.path)
		if err != nil {
			return nil, err
		}
		parent := "."
		for index, name := range components {
			children := expected[parent]
			if children == nil {
				children = make(map[string]modelInputChild)
				expected[parent] = children
			}
			isDirectory := index < len(components)-1
			if previous, exists := children[name]; exists && previous.directory != isDirectory {
				return nil, fmt.Errorf("model input path changes type at %q", name)
			}
			children[name] = modelInputChild{directory: isDirectory}
			parent = path.Join(parent, name)
		}
	}
	return expected, nil
}
