package main

import (
	"encoding/json"
	"strings"
)

type modelTrace struct {
	Kind, Model, Path, Entry, Symbol string
	Occurrence                       []string
}

type traceIndex struct {
	Traces         []modelTrace
	ActionBindings []providerSite
}

// Follow the qualified occurrence and the generated table, not a substring
// match on a use case number. A missing route needs an explicit disposition.
func (p *graphPlan) traceCoverage(raw []byte) error {
	var index traceIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return err
	}
	p.providers(index.ActionBindings)
	if len(index.Traces) == 0 {
		return nil
	}
	routes := map[string]bool{}
	tables := map[string]bool{}
	for _, row := range index.ActionBindings {
		key := strings.Join(row.Occurrence, "/")
		routes[key+"/"+row.Route] = true
		tables[key+"/"+row.Table.Path+"/"+row.Table.Symbol] = true
	}
	for _, trace := range index.Traces {
		if trace.Kind != "action" && trace.Kind != "lifecycle" && trace.Kind != "transition" {
			continue
		}
		if !trace.matched(tables, routes) {
			p.missingRoute(trace)
		}
	}
	return nil
}
