package modelruntime

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (p *Program) checkProviders(name string, state *machine, providers Providers) error {
	needed, visited := map[string]bool{}, map[string]bool{}
	var graph func(*action, string)
	var body func([]statement, string)
	call := func(name, site string) error {
		resolved, behavior, err := p.action(name)
		if err != nil {
			return err
		}
		if slices.Contains(p.table.Providers, resolved) {
			needed[site] = true
		} else if !visited[resolved] {
			visited[resolved] = true
			graph(behavior, resolved)
		}
		return nil
	}
	walkBlock := func(block *block, scope string) {
		if block != nil {
			if block.Graph != nil {
				graph(block.Graph, scope)
			}
			body(block.Statements, scope)
		}
	}
	body = func(statements []statement, scope string) {
		for _, stmt := range statements {
			walkBlock(stmt.Body, scope)
			walkBlock(stmt.Then, scope)
			walkBlock(stmt.Else, scope)
		}
	}
	graph = func(action *action, scope string) {
		if action.Scope != "" {
			scope = action.Scope
		}
		for i := range action.Nodes {
			node := &action.Nodes[i]
			site := stepScope(node, scope)
			if _, exists := p.table.SiteProviders[site]; exists {
				needed[site] = true
			}
			for _, name := range node.Performs {
				// Load has already resolved every performed action.
				_ = call(name, site)
			}
			body(node.Body, site)
			walkBlock(node.Block, site)
		}
	}
	walkBehaviors := func(items []behavior) {
		for _, item := range items {
			body(item.Body, item.Scope)
		}
	}
	if state == nil {
		if err := call(name, name); err != nil {
			return err
		}
	} else {
		for _, vertex := range state.Vertices {
			walkBehaviors(vertex.Entry)
			walkBehaviors(vertex.Do)
			walkBehaviors(vertex.Exit)
		}
		for _, entry := range state.EntryTransitions {
			walkBehaviors(entry.Effect)
		}
		for _, link := range state.Transitions {
			walkBehaviors(link.Effect)
		}
	}
	var missing []string
	for _, site := range slices.Sorted(maps.Keys(needed)) {
		if providers[site] == nil {
			missing = append(missing, site)
		}
	}
	if len(missing) != 0 {
		return fmt.Errorf("%s: missing provider bindings for %s", name, strings.Join(missing, ", "))
	}
	return nil
}

func (r *execution) callProvider(site string, local *frame, signature []pin, names []string) (modelvalue.Slots, error) {
	callback := r.providers[site]
	if callback == nil {
		return nil, fmt.Errorf("missing provider binding for %s", site)
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	input, err := selectSlots(local, signature, acceptsInput)
	if err != nil {
		return nil, err
	}
	r.trace = append(r.trace, Step{Kind: "provider", Name: site})
	result, err := callback(r.ctx, copySlots(input))
	if err != nil {
		return nil, fmt.Errorf("provider %s: %w", site, err)
	}
	outputs := make(map[string]pin)
	for _, feature := range signature {
		if returnsOutput(feature.Direction) && (names == nil || slices.Contains(names, feature.Name)) {
			outputs[feature.Name] = feature
		}
	}
	for _, name := range slices.Sorted(maps.Keys(result)) {
		if _, declared := outputs[name]; !declared {
			return nil, fmt.Errorf("provider %s sent undeclared output %q", site, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(outputs)) {
		if err := r.program.checkValue(outputs[name], result[name]); err != nil {
			return nil, fmt.Errorf("provider %s: %w", site, err)
		}
	}
	bound := copySlots(result)
	for name := range outputs {
		// An absent optional receipt is still supplied by the provider.
		if _, supplied := bound[name]; !supplied {
			bound[name] = nil
		}
	}
	return bound, nil
}

func (p *Program) isType(actual, expected string) bool {
	pending, seen := []string{actual}, map[string]bool{}
	for len(pending) != 0 {
		name := pending[0]
		pending = pending[1:]
		if name == expected {
			return true
		}
		if !seen[name] {
			seen[name] = true
			pending = append(pending, p.table.Supertypes[name]...)
		}
	}
	return false
}

func (p *Program) checkValue(feature pin, value modelvalue.Value) error {
	if value == nil {
		if feature.Optional {
			return nil
		}
		return fmt.Errorf("required pin %q is absent", feature.Name)
	}
	if len(feature.Types) == 0 {
		return nil
	}
	if sequence, ok := value.(modelvalue.Sequence); ok {
		if len(sequence) == 0 && !feature.Optional {
			return fmt.Errorf("required pin %q is empty", feature.Name)
		}
		for _, item := range sequence {
			if err := p.checkValue(feature, item); err != nil {
				return err
			}
		}
		return nil
	}
	actual := valueType(value)
	if slices.ContainsFunc(feature.Types, func(expected string) bool {
		// Generated enumeration pins use the model's textual literal.
		return p.isType(actual, expected) ||
			actual == "ScalarValues::String" && slices.Contains(p.table.Enumerations, expected)
	}) {
		return nil
	}
	return fmt.Errorf("pin %q got %T (%s), want %s", feature.Name, value, actual, strings.Join(feature.Types, " or "))
}

func valueType(value modelvalue.Value) string {
	switch v := value.(type) {
	case modelvalue.Record:
		return v.Type
	case *modelvalue.Record:
		if v != nil {
			return v.Type
		}
	case bool:
		return "ScalarValues::Boolean"
	case int64:
		return "ScalarValues::Integer"
	case string:
		return "ScalarValues::String"
	}
	return ""
}
