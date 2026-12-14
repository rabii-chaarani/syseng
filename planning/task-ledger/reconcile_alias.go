package main

import (
	"maps"
)

func (p *graphPlan) aliases(paths map[string]string) {
	for id, next := range paths {
		n := p.nodes[id]
		n.ID = next
		p.nodes[next] = n
		delete(p.nodes, id)
	}
	for pair, reason := range maps.Clone(p.edges) {
		consumer, producer := pair[0], pair[1]
		if v := paths[consumer]; v != "" {
			consumer = v
		}
		if v := paths[producer]; v != "" {
			producer = v
		}
		if consumer != pair[0] || producer != pair[1] {
			delete(p.edges, pair)
			p.depend(consumer, producer, reason)
		}
	}
}
