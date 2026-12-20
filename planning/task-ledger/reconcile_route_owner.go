package main

import (
	"strings"
)

func (p *graphPlan) consumerOf(occurrence []string) string {
	if len(occurrence) == 0 {
		return "Syseng.assemble.red"
	}
	parts := strings.Split(occurrence[len(occurrence)-1], "__")
	name := parts[len(parts)-1]
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if strings.EqualFold(t.WorkItem, name) && id == t.WorkItem+".check" {
			return id
		}
	}
	return "Syseng.assemble.red"
}
