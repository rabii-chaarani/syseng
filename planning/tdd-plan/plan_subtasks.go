// Compose the opt-in breakdown from the final scheduled records. Native
// qualification and endpoint projection have already applied their scope to
// those records, and the validated OpenSysML schedule still orders parents.
// The plan's existing JSON fields carry scope and case references to the projector.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

// addTaskSubtasks uses the task map key as the authoritative parent ID.
func (p *generatedPlan) addTaskSubtasks(enabled bool) error {
	if !enabled {
		return nil
	}
	sources := make([]tasksubtasks.Source, 0, len(p.OrderedKeys))
	briefs := make(map[string]acceptance.Brief)
	for _, id := range p.OrderedKeys {
		var source struct {
			tasksubtasks.Source
			AcceptanceCriteria []acceptance.Criterion
			AcceptanceGap      string
		}
		if err := json.Unmarshal(p.Tasks[id], &source); err != nil {
			return fmt.Errorf("read subtask scope for %s: %w", id, err)
		}
		source.ID = id
		if os.Getenv("SYSENG_ACCEPTANCE") == "1" && (source.Phase == "green" || source.Phase == "red") {
			briefs[id] = acceptance.Brief{Criteria: source.AcceptanceCriteria, Gap: source.AcceptanceGap}
		}
		sources = append(sources, source.Source)
	}
	var err error
	p.Subtasks, err = tasksubtasks.Generate(sources)
	if err != nil {
		return err
	}
	for id, b := range briefs {
		b.Describe(p.Subtasks[id])
	}
	return nil
}
