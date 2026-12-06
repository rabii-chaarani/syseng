// The digest authenticates exact encoded groups. Count their observations
// in the same pass, and report the parent if an encoding fails.
// The digest orders parents separately from the steps inside each group.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

func encodeSubtaskGroups(groups map[string][]tasksubtasks.Step) (map[string]string, int, error) {
	definitions := make(map[string]string, len(groups))
	total := 0
	for parent, steps := range groups {
		encoded, err := json.Marshal(steps)
		if err != nil {
			return nil, 0, fmt.Errorf("encode subtasks for %s: %w", parent, err)
		}
		definitions[parent] = string(encoded)
		total += len(steps)
	}
	return definitions, total, nil
}
