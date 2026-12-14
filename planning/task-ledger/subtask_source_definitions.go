// Generate from the snapshot once so digest validation and the final
// report use the same definitions and count.
package main

import "github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"

func generateTaskSubtaskDefinitions(sources []tasksubtasks.Source) (map[string][]tasksubtasks.Step, map[string]string, int, error) {
	groups, err := tasksubtasks.Generate(sources)
	if err != nil {
		return nil, nil, 0, err
	}
	definitions, total, err := encodeSubtaskGroups(groups)
	return groups, definitions, total, err
}
