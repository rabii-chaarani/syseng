package modeladapter

import (
	"context"
	"encoding/json"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// A dependency on a part records a component dependency. A dependency
// on a port definition requires an effective port of that type.
func architectureChecks(ctx context.Context, root, sysml string, sources []string) (*bc.ModelDiagnostics, error) {
	model, err := exportModelAPI(ctx, root, sysml, sources)
	if err != nil {
		return nil, err
	}
	index := map[string]apiElement{}
	for _, e := range model.elements {
		index[e.ID] = e
	}
	edges := map[string][]string{}
	var findings bc.ModelDiagnostics
	report := func(rule bc.UC01CheckKind, elements ...string) {
		for _, element := range elements {
			findings.Entries = append(findings.Entries, bc.ModelDiagnostic{Severity: "architecture", Text: string(rule), SourceLocation: &element})
		}
	}
	for _, e := range model.elements {
		if e.Type != "Dependency" {
			continue
		}
		for _, client := range e.Client {
			c := index[client.ID]
			if c.Type != "PartDefinition" && c.Type != "PartUsage" {
				continue
			}
			for _, supplier := range e.Supplier {
				s := index[supplier.ID]
				switch s.Type {
				case "PartDefinition", "PartUsage":
					edges[c.QualifiedName] = append(edges[c.QualifiedName], s.QualifiedName)
				case "PortDefinition":
					if !hasPort(c, s.ID, index) {
						report(bc.UC01CheckKindRequiredApis, c.QualifiedName, s.QualifiedName)
					}
				}
			}
		}
	}
	if cycle := componentCycle(edges); len(cycle) > 0 {
		report(bc.UC01CheckKindComponentCycles, cycle...)
	}
	if len(findings.Entries) > 0 {
		return &findings, nil
	}
	return nil, nil
}

func hasPort(component apiElement, required string, index map[string]apiElement) bool {
	for _, ref := range component.EffectiveUsage {
		port := index[ref.ID]
		var types []apiReference
		if port.Type == "PortUsage" && json.Unmarshal(port.TypedBy, &types) == nil && slices.Contains(types, apiReference{ID: required}) {
			return true
		}
	}
	return false
}

func componentCycle(edges map[string][]string) []string {
	visited := map[string]bool{}
	active := map[string]int{}
	var path []string
	var visit func(string) []string
	visit = func(name string) []string {
		if i, ok := active[name]; ok {
			return slices.Clone(path[i:])
		}
		if visited[name] {
			return nil
		}
		visited[name] = true
		active[name] = len(path)
		path = append(path, name)
		for _, next := range edges[name] {
			if cycle := visit(next); cycle != nil {
				return cycle
			}
		}
		path = path[:len(path)-1]
		delete(active, name)
		return nil
	}
	for name := range edges {
		if cycle := visit(name); cycle != nil {
			slices.Sort(cycle)
			return cycle
		}
	}
	return nil
}
