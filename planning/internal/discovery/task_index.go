package discovery

import (
	"fmt"
)

func indexTasks(tasks []Task) (map[string]Task, error) {
	indexed := make(map[string]Task, len(tasks))
	for _, task := range tasks {
		if !canonicalID(task.ID) {
			return nil, fmt.Errorf("behavior discovery task ID must be nonempty and canonical")
		}
		if _, exists := indexed[task.ID]; exists {
			return nil, fmt.Errorf("duplicate behavior discovery task %s", task.ID)
		}
		if hasDuplicates(task.Cases) {
			return nil, fmt.Errorf("task %s has duplicate verification cases", task.ID)
		}
		if hasDuplicates(task.Prerequisites) {
			return nil, fmt.Errorf("task %s has duplicate prerequisites", task.ID)
		}
		indexed[task.ID] = task
	}
	return indexed, nil
}
