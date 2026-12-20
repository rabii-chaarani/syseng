package discovery

import (
	"fmt"
	"strings"
)

func registerCaseOwners(task Task, owners map[string]string) error {
	for _, caseID := range task.Cases {
		if !canonicalID(caseID) {
			return fmt.Errorf("task %s has an empty verification case ID", task.ID)
		}
		if previous, exists := owners[caseID]; exists {
			return fmt.Errorf("multiple Green owners for verification case %s: %s and %s", caseID, previous, task.ID)
		}
		owners[caseID] = task.ID
	}
	return nil
}

func ownsBehavior(task Task) bool {
	return strings.EqualFold(task.Phase, "green") && !strings.HasPrefix(task.ID, "Behavior.")
}
