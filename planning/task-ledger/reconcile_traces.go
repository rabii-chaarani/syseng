package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type modelTrace struct {
	Kind, Model, Path, Entry, Symbol string
	Occurrence                       []string
}

type traceIndex struct {
	Traces         []modelTrace
	ActionBindings []providerSite
	Verification   []struct {
		ID    string
		Owner []string
	}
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
		occurrence := strings.Join(trace.Occurrence, "/")
		symbol := trace.Symbol
		if trace.Kind == "action" && strings.HasPrefix(symbol, "Run") {
			symbol = "TableWorkflow" + strings.TrimPrefix(symbol, "Run")
		}
		mapped := tables[occurrence+"/"+trace.Path+"/"+symbol]
		if trace.Kind == "lifecycle" {
			mapped = routes[occurrence+"/"+trace.Model]
		}
		if mapped && trace.Symbol != "" && occurrence != "" {
			continue
		}
		consumer := p.consumerOf(trace.Occurrence)
		if _, ok := p.tasks[consumer]; !ok {
			continue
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
	return nil
}

func (p *graphPlan) consumerOf(occurrence []string) string {
	if len(occurrence) == 0 {
		return "Syseng.assemble.red"
	}
	parts := strings.Split(occurrence[len(occurrence)-1], "__")
	name := parts[len(parts)-1]
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if strings.EqualFold(t.WorkItem, name) && id == t.WorkItem+".check" {
			return id
		}
	}
	return "Syseng.assemble.red"
}
