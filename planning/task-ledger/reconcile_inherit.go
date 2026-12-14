package main

import (
	"strings"
)

// A newly split child must not bypass a prerequisite that held its original
// Red. Link to that missing condition, never the blocked parent itself.
func (p *graphPlan) inheritRedConditions() {
	requirements := map[string][]string{}
	for pair, reason := range p.edges {
		if reason == "recorded blocker" {
			requirements[pair[0]] = append(requirements[pair[0]], pair[1])
		}
	}
	for _, n := range p.nodes {
		if n.Kind != "red" || strings.HasPrefix(n.ID, "Behaviour.DesignControl.UC01.") {
			continue
		}
		for _, condition := range requirements[n.Parent+".red"] {
			p.depend(n.ID, condition, "confirm the intended Red can be reached")
		}
	}
}
