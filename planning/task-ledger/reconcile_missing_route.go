package main

import (
	"fmt"
	"strings"
)

func (p *graphPlan) missingRoute(trace modelTrace) {
	occurrence := strings.Join(trace.Occurrence, "/")
	consumer := p.consumerOf(trace.Occurrence)
	if _, ok := p.tasks[consumer]; !ok {
		return
	}
	resolution := p.resolve(consumer, "missing "+trace.Kind+" route "+trace.Model, fmt.Sprintf("Establish the execution route and observable outcome for %s at %s using %s (%s).", trace.Model, occurrence, trace.Path, trace.Symbol))
	// No direct proof of a smaller scope: protect every possible Red at
	// this occurrence. Never infer a caller from a similar test name.
	for _, n := range p.nodes {
		if n.Kind != "red" {
			continue
		}
		if p.tasks[n.Parent].WorkItem+".check" == consumer {
			p.depend(n.ID, resolution, "unresolved allocation on the same component")
		}
	}
}
