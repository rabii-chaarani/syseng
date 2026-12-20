package main

func (p *graphPlan) classify() {
	// Tie unconsumed component changes to the first applicable verification.
	// Support tooling remains visible in the audit outside the delivery chain.
	consumed := map[string]bool{}
	for _, deps := range p.dependencies {
		for _, id := range deps {
			consumed[id] = true
		}
	}
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if p.retained[id] || consumed[id] || t.Phase == nil {
			continue
		}
		if *t.Phase == "green" || id == "WindowsX64.runner.readiness" {
			p.assignConsumer(t)
		} else if *t.Phase == "verification" {
			p.missingConsumer(t)
		}
	}
}
