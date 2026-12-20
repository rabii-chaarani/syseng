package main

import (
	"fmt"
)

func (p *graphPlan) unresolvedReferences() error {
	for pair, reason := range p.edges {
		if _, ok := p.tasks[pair[0]]; !ok {
			if _, created := p.nodes[pair[0]]; !created {
				return fmt.Errorf("missing consumer %s", pair[0])
			}
		}
		if _, ok := p.tasks[pair[1]]; ok {
			continue
		}
		if _, created := p.nodes[pair[1]]; created {
			continue
		}
		delete(p.edges, pair)
		parent := pair[0]
		owner := p.tasks[parent].WorkItem
		if n, created := p.nodes[parent]; created {
			owner = n.Owner
			parent = n.Parent
		}
		if owner == "" {
			return fmt.Errorf("no allocation for %s", pair[0])
		}
		id := p.resolve(parent, "missing "+pair[1], "Identify and verify the missing supplier "+pair[1]+" for "+pair[0]+" ("+reason+").")
		if pair[0] != parent {
			p.depend(pair[0], id, "missing supplier")
		}
	}
	return nil
}
