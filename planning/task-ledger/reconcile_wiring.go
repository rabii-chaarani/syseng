package main

import "strings"

// The planner's obligations use explicit phase suffixes. The ledger preserves
// its historical convention: the implementation ID itself names Green.
func (p *graphPlan) wireBehaviourDependencies() {
	for pair, reason := range p.edges {
		dep, green := strings.CutSuffix(pair[1], ".green")
		if !green || !strings.HasPrefix(dep, "Behavior.") {
			continue
		}
		if _, ok := p.nodes[dep]; ok {
			delete(p.edges, pair)
			p.depend(pair[0], dep, reason)
		}
	}
}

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
