package main

func (p *graphPlan) guardGenerated(guard string, changed map[string]bool, broad bool) {
	for _, n := range p.nodes {
		if n.Kind != "red" && n.Kind != "green" {
			continue
		}
		if broad || affectedCase(n.ID, n.Cases, changed) {
			p.depend(n.ID, guard, "unapproved model inputs")
		}
	}
}
