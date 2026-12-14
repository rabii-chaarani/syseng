package main

import (
	"strings"
)

func (p *graphPlan) changedOwners(before, s snapshot) {
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if t.State != "completed" || p.retained[id] || t.Phase == nil || *t.Phase == "red" {
			continue
		}
		if scopeHash(before, t.WorkItem) != scopeHash(s, t.WorkItem) {
			p.requireProof(id, "Recheck the original acceptance criteria against the changed inputs for "+id, s)
		}
	}
}
func canonicalComponent(owner string) string {
	local := owner[strings.LastIndex(owner, ".")+1:]
	if local == "" {
		return owner
	}
	return strings.ToUpper(local[:1]) + local[1:]
}
