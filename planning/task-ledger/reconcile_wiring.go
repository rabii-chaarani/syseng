package main

import (
	"strings"
)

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
