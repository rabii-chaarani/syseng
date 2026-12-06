// Reject duplicates across both record sets. A child ID identifies a
// specific observation and cannot shadow another child or an existing task.
package tasksubtasks

import "fmt"

func validateStepIDs(groups map[string][]Step, parents map[string]bool) error {
	seen := make(map[string]bool)
	for _, steps := range groups {
		for _, step := range steps {
			if parents[step.ID] || seen[step.ID] {
				return fmt.Errorf("subtask ID already exists: %s", step.ID)
			}
			seen[step.ID] = true
		}
	}
	return nil
}
