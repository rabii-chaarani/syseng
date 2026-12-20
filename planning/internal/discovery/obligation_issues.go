package discovery

import (
	"maps"
	"slices"
	"strings"
)

type obligationIssues map[string]bool

func (issues obligationIssues) add(issue string) {
	if issue != "" {
		issues[issue] = true
	}
}

func (issues obligationIssues) join() string {
	return strings.Join(slices.Sorted(maps.Keys(issues)), "; ")
}

func (issues obligationIssues) noteGeneratedIDCollisions(tasks map[string]Task, id, prefix string) {
	if existing, exists := tasks[id+".red"]; exists {
		issues[prefix+" Red ID collides with existing task "+existing.ID] = true
	}
	if existing, exists := tasks[id+".green"]; exists {
		issues[prefix+" Green ID collides with existing task "+existing.ID] = true
	}
}
