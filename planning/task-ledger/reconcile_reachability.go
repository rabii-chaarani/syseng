package main

import "slices"

// Keep pre-migration reachability separate from the report of the resulting
// edges, so tooling and missing product obligations can be distinguished.
func (p *graphPlan) outsideDelivery() {
	seen := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		for _, dep := range p.dependencies[id] {
			visit(dep)
		}
	}
	visit("Syseng.integrated-evidence")
	for _, id := range sortedIDs(p.tasks) {
		if !seen[id] && !p.retained[id] {
			p.report.Outside = append(p.report.Outside, id)
		}
	}
}

func (p *graphPlan) depend(consumer, producer, reason string) {
	if slices.Contains(p.dependencies[consumer], producer) {
		return
	}
	p.edges[[2]string{consumer, producer}] = reason
}
