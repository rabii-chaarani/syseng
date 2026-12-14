package discovery

import (
	"slices"
	"strings"
)

func greenParents(tasks []Task) ([]Task, error) {
	parents := make([]Task, 0, len(tasks))
	caseOwners := make(map[string]string)
	for _, task := range tasks {
		if !ownsBehavior(task) || len(task.Cases) == 0 {
			continue
		}
		if err := registerCaseOwners(task, caseOwners); err != nil {
			return nil, err
		}
		parents = append(parents, task)
	}
	slices.SortFunc(parents, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })
	return parents, nil
}
