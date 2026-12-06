// Compose the opt-in breakdown from the final scheduled records. Native
// qualification and endpoint projection have already applied their scope to
// those records, and the validated OpenSysML schedule still orders parents.
// The plan's existing JSON fields carry scope and case references to the projector.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

// addTaskSubtasks uses the task map key as the authoritative parent ID.
func (p *generatedPlan) addTaskSubtasks(enabled bool) error {
	if !enabled {
		return nil
	}
	sources := make([]tasksubtasks.Source, 0, len(p.OrderedKeys))
	for _, id := range p.OrderedKeys {
		var source tasksubtasks.Source
		if err := json.Unmarshal(p.Tasks[id], &source); err != nil {
			return fmt.Errorf("read subtask scope for %s: %w", id, err)
		}
		source.ID = id
		sources = append(sources, source)
	}
	var err error
	p.Subtasks, err = tasksubtasks.Generate(sources)
	return err
}
