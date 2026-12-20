package main

import (
	"fmt"
	"strings"
)

// Attribute new concrete provider sites to the model occurrence. Unrecognised
// allocations must be resolved before assembly instead of guessing an owner.
func (p *graphPlan) providers(bindings []providerSite) {
	for _, b := range bindings {
		if b.Kind != "provider-dispatch" {
			continue
		}
		consumer := p.consumerOf(b.Occurrence)
		if _, ok := p.tasks[consumer]; !ok {
			continue
		}
		if b.Site.Scope == "" || b.Route == "" || len(b.Occurrence) == 0 {
			p.resolve(consumer, "unallocated provider "+hashValue(b), "Identify the exact model provider, owner and consumer for "+b.Model)
			continue
		}
		proof := fmt.Sprintf("Verify %s on %s through %s with correlated production provider evidence.", b.Site.Scope, strings.Join(b.Occurrence, "/"), b.Route)
		p.resolve(consumer, "provider "+b.Site.Scope, proof)
	}
}

type providerSite struct {
	Kind, Model, Route string
	Occurrence         []string
	Site               struct{ Scope string }
	Table              struct{ Path, Symbol string }
}
